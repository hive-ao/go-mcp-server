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

// call is one weather-cli invocation. args are the command path and
// --name=value flags; positional values (search query, API path, place ids)
// go after "--" so a query such as "-site:example.com foo" is never read as a
// flag. body, when set, is the API request body, handed over as --input=<file>.
type call struct {
	args       []string
	positional []string
	body       []byte
}

// argv returns the full weather-cli argument list. The agent flags go before
// "--": climcp.Run appends them last, which would turn them into search words.
func (c call) argv(bodyFile string) []string {
	full := append([]string{}, c.args...)
	if bodyFile != "" {
		full = append(full, "--input="+bodyFile)
	}
	full = append(full, "--agent", "--json")
	if len(c.positional) > 0 {
		full = append(append(full, "--"), c.positional...)
	}
	return full
}

// envelope is weather-cli's --agent response. weather-cli writes a failure to
// standard error, a success to standard output.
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
// *climcp.AgentError ("quota: …", "auth: …", "not_allowed: …") on failure.
func run(ctx context.Context, bin string, c call) (json.RawMessage, error) {
	bodyFile := ""
	if len(c.body) > 0 {
		f, err := os.CreateTemp("", "weather-mcp-body-*.json")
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

	cmd := exec.CommandContext(ctx, bin, c.argv(bodyFile)...)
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

// register adds a tool that maps its input to a weather-cli call. A rejected
// input and a CLI failure both come back as tool errors.
func register[In any](s *mcp.Server, tool *mcp.Tool, bin string, build func(In) (call, error)) {
	mcp.AddTool(s, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		c, err := build(in)
		var data json.RawMessage
		if err == nil {
			data, err = run(ctx, bin, c)
		}
		if err != nil {
			res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}
			res.SetError(err)
			return res, nil, nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}, nil, nil
	})
}

// flags builds weather-cli flags. Every flag uses the --name=value form so a
// value that starts with "-" is never read as another flag.
type flags []string

func (f *flags) str(name, v string) {
	if v = strings.TrimSpace(v); v != "" {
		*f = append(*f, "--"+name+"="+v)
	}
}

func (f *flags) num(name string, v int) {
	if v != 0 {
		*f = append(*f, "--"+name+"="+strconv.Itoa(v))
	}
}

// on adds a boolean switch that is off by default.
func (f *flags) on(name string, v bool) {
	if v {
		*f = append(*f, "--"+name)
	}
}

// opt adds a boolean flag whose default is not "off" (an explicit false matters).
func (f *flags) opt(name string, v *bool) {
	if v != nil {
		*f = append(*f, "--"+name+"="+strconv.FormatBool(*v))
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

// query trims a search query and refuses an empty one.
func query(q string) (string, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return "", errors.New("query가 비어 있습니다")
	}
	return q, nil
}

// float adds a --name=value flag for a number that may legitimately be zero.
func (f *flags) float(name string, v *float64) {
	if v != nil {
		*f = append(*f, "--"+name+"="+strconv.FormatFloat(*v, 'f', -1, 64))
	}
}
