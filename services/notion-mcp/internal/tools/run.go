// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// call is one notion-cli invocation. args are the command path and
// --name=value flags; positional values (ids, search text, comment text) go
// after "--" so a text such as "-draft" is never read as a flag. body, when
// set, is the API request body, handed over as --input=<file>.
type call struct {
	args       []string
	positional []string
	body       []byte
}

// argv returns the full notion-cli argument list. profile selects a profile
// ("" keeps the CLI's default). The agent flags go before "--": climcp.Run
// appends them last, which would turn them into positional values.
func (c call) argv(profile, bodyFile string) []string {
	var full []string
	if profile != "" {
		full = append(full, "--profile="+profile)
	}
	full = append(full, c.args...)
	if bodyFile != "" {
		full = append(full, "--input="+bodyFile)
	}
	full = append(full, "--agent", "--json")
	if len(c.positional) > 0 {
		full = append(append(full, "--"), c.positional...)
	}
	return full
}

// envelope is notion-cli's --agent response. notion-cli writes a failure to
// standard error and a success to standard output.
type envelope struct {
	Status string             `json:"status"`
	Data   json.RawMessage    `json:"data"`
	Error  *climcp.AgentError `json:"error"`
}

func parseEnvelope(b []byte) (envelope, bool) {
	var env envelope
	if json.Unmarshal(bytes.TrimSpace(b), &env) != nil || env.Status == "" {
		return env, false
	}
	return env, true
}

// run executes bin and unwraps the agent envelope: the data on success, a
// *climcp.AgentError ("auth: …", "not_allowed: …") on failure.
func run(ctx context.Context, bin, profile string, c call) (json.RawMessage, error) {
	bodyFile := ""
	if len(c.body) > 0 {
		f, err := os.CreateTemp("", "notion-mcp-body-*.json")
		if err != nil {
			return nil, fmt.Errorf("임시 파일을 만들 수 없습니다: %w", err)
		}
		defer os.Remove(f.Name())
		_, werr := f.Write(c.body)
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			return nil, fmt.Errorf("임시 파일에 쓸 수 없습니다: %w", werr)
		}
		bodyFile = f.Name()
	}

	cmd := exec.CommandContext(ctx, bin, c.argv(profile, bodyFile)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()

	env, ok := parseEnvelope(stdout.Bytes())
	if !ok {
		env, ok = parseEnvelope(stderr.Bytes())
	}
	if !ok {
		if runErr != nil {
			var exit *exec.ExitError
			if errors.As(runErr, &exit) || errors.Is(runErr, context.Canceled) || errors.Is(runErr, context.DeadlineExceeded) {
				return nil, fmt.Errorf("%s 실행 실패: %w (stderr: %s)", bin, runErr, strings.TrimSpace(stderr.String()))
			}
			return nil, fmt.Errorf("%s를 실행할 수 없습니다: %w", bin, runErr)
		}
		return nil, fmt.Errorf("%s 응답을 파싱할 수 없습니다", bin)
	}
	if env.Status == "error" {
		if env.Error != nil {
			return nil, env.Error
		}
		return nil, fmt.Errorf("%s 명령이 실패했습니다 (status=error)", bin)
	}
	return env.Data, nil
}

// profiled is implemented by inputs that embed climcp.ProfileInput.
type profiled interface{ CLIProfile() string }

func profileOf[In any](in In) string {
	if p, ok := any(in).(profiled); ok {
		return p.CLIProfile()
	}
	return ""
}

// register adds a tool that maps its input to a notion-cli call. A rejected
// input and a CLI failure both come back as tool errors.
func register[In any](s *mcp.Server, tool *mcp.Tool, bin string, build func(In) (call, error)) {
	mcp.AddTool(s, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		c, err := build(in)
		var data json.RawMessage
		if err == nil {
			data, err = run(ctx, bin, profileOf(in), c)
		}
		if err != nil {
			res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}
			res.SetError(err)
			return res, nil, nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}, nil, nil
	})
}

// flags builds notion-cli flags. Every flag uses the --name=value form so a
// value that starts with "-" is never read as another flag.
type flags []string

func (f *flags) str(name, v string) {
	if v = strings.TrimSpace(v); v != "" {
		*f = append(*f, "--"+name+"="+v)
	}
}

func (f *flags) num(name string, v int) {
	if v > 0 {
		*f = append(*f, "--"+name+"="+strconv.Itoa(v))
	}
}

func (f *flags) on(name string, v bool) {
	if v {
		*f = append(*f, "--"+name)
	}
}

// each adds one --name=value per entry, keeping the order (the CLI flags that
// repeat: --text, --field).
func (f *flags) each(name string, values []string) {
	for _, v := range values {
		*f = append(*f, "--"+name+"="+v)
	}
}

// fields adds one --field=key=value per entry, in key order.
func (f *flags) fields(m map[string]string) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		*f = append(*f, "--field="+k+"="+m[k])
	}
}

// jsonFlag adds --name=<json> after checking that v is a JSON value of the
// wanted kind ('{' object or '[' array). The CLI reads a value that starts with
// "@" as a file and "-" as standard input; checking the kind here keeps an agent
// from pointing it at a local file.
func (f *flags) jsonFlag(name, v string, kind byte) error {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	if v[0] != kind || !json.Valid([]byte(v)) {
		want := "JSON 객체"
		if kind == '[' {
			want = "JSON 배열"
		}
		return fmt.Errorf("%s는 %s여야 합니다", name, want)
	}
	*f = append(*f, "--"+name+"="+v)
	return nil
}

// need refuses an empty required value.
func need(name, v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", fmt.Errorf("%s가 비어 있습니다", name)
	}
	return v, nil
}

// Paging is embedded in the inputs of the commands that list results.
type Paging struct {
	Limit  int    `json:"limit,omitempty" jsonschema:"max results to return (default 100, at most 100 per request unless all is set)"`
	All    bool   `json:"all,omitempty" jsonschema:"fetch every page of results until there is no next page (limit then caps the total)"`
	Cursor string `json:"cursor,omitempty" jsonschema:"continue from this position (next_cursor of the previous response)"`
}

func (p Paging) apply(f *flags) {
	f.num("limit", p.Limit)
	f.on("all", p.All)
	f.str("cursor", p.Cursor)
}
