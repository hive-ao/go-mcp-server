// @author Seok Kyun. Choi.
// @since 2026-11-04
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// agentArgs appends the agent flags. terraform-cli takes no "--" separated
// tail, so they simply go last (as with climcp.Run).
func agentArgs(args []string) []string {
	return append(append([]string{}, args...), "--agent", "--json")
}

// cliError is terraform-cli's --agent error. Error() is "code: message" like
// climcp.AgentError; extra fields of the error object (exit_code, diagnostics
// with file/line, output holding the fmt diff) follow as JSON, which
// climcp.Run would drop.
type cliError struct {
	Code    string
	Message string
	Raw     json.RawMessage
}

func (e *cliError) Error() string {
	text := e.Code + ": " + e.Message
	var fields map[string]json.RawMessage
	if json.Unmarshal(e.Raw, &fields) == nil && len(fields) > 2 {
		text += "\n" + string(e.Raw)
	}
	return text
}

// run executes bin with args plus the agent flags and unwraps terraform-cli's agent envelope.
func run(ctx context.Context, bin string, args []string) (json.RawMessage, error) {
	cmd := exec.CommandContext(ctx, bin, agentArgs(args)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()

	var env struct {
		Status string          `json:"status"`
		Data   json.RawMessage `json:"data"`
		Error  json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		if runErr != nil {
			return nil, fmt.Errorf("%s 실행 실패: %w (stderr: %s)", bin, runErr, stderr.String())
		}
		return nil, fmt.Errorf("%s 응답을 파싱할 수 없습니다: %w", bin, err)
	}
	if env.Status == "error" {
		if len(env.Error) == 0 {
			return nil, fmt.Errorf("%s 명령이 실패했습니다 (status=error)", bin)
		}
		var head struct {
			Code    json.RawMessage `json:"code"`
			Message string          `json:"message"`
		}
		_ = json.Unmarshal(env.Error, &head)
		code := strings.Trim(string(head.Code), `"`)
		return nil, &cliError{Code: code, Message: head.Message, Raw: env.Error}
	}
	return env.Data, nil
}

// register adds a tool that maps its input to terraform-cli arguments. A build
// error (bad input) and a CLI failure both come back as tool errors.
func register[In any](s *mcp.Server, tool *mcp.Tool, bin string, build func(In) ([]string, error)) {
	mcp.AddTool(s, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		a, err := build(in)
		var data json.RawMessage
		if err == nil {
			data, err = run(ctx, bin, a)
		}
		if err != nil {
			res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}
			res.SetError(err)
			return res, nil, nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}, nil, nil
	})
}

// args builds terraform-cli arguments. Flags always use the --name=value form
// so a value starting with "-" is never read as another flag; positional
// values starting with "-" are refused (terraform-cli would parse them as its
// own flags). The first problem is kept in err.
type args struct {
	list []string
	err  error
}

func newArgs(path ...string) *args { return &args{list: append([]string{}, path...)} }

// pos appends a required positional argument.
func (a *args) pos(name, v string) *args {
	if v == "" {
		return a.fail(fmt.Errorf("%s 값이 필요합니다", name))
	}
	return a.opt(name, v)
}

// opt appends an optional positional argument (skipped when empty).
func (a *args) opt(name, v string) *args {
	if v == "" {
		return a
	}
	if strings.HasPrefix(v, "-") {
		return a.fail(fmt.Errorf("%s %q가 -로 시작합니다 — CLI 플래그로 읽힐 수 있어 받지 않습니다", name, v))
	}
	a.list = append(a.list, v)
	return a
}

// posList appends positional arguments; required means at least one.
func (a *args) posList(name string, vs []string, required bool) *args {
	if required && len(vs) == 0 {
		return a.fail(fmt.Errorf("%s 값이 하나 이상 필요합니다", name))
	}
	for _, v := range vs {
		a.pos(name, v)
	}
	return a
}

func (a *args) str(flag, v string) *args {
	if v != "" {
		a.list = append(a.list, "--"+flag+"="+v)
	}
	return a
}

func (a *args) strs(flag string, vs []string) *args {
	for _, v := range vs {
		a.list = append(a.list, "--"+flag+"="+v)
	}
	return a
}

func (a *args) num(flag string, v int) *args {
	if v != 0 {
		a.list = append(a.list, "--"+flag+"="+strconv.Itoa(v))
	}
	return a
}

func (a *args) flag(flag string, on bool) *args {
	if on {
		a.list = append(a.list, "--"+flag)
	}
	return a
}

func (a *args) fail(err error) *args {
	if a.err == nil {
		a.err = err
	}
	return a
}

// done returns the arguments.
func (a *args) done() ([]string, error) { return a.list, a.err }
