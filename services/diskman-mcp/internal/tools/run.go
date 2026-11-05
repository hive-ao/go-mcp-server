// @author Seok Kyun. Choi.
// @since 2026-11-05
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// diskman's --agent envelope differs from the hive CLIs' {status,data}:
//
//	{"ok":true,"data":{…},"warnings":[…]}
//	{"ok":false,"error":{"code","message","human_command"},"data":{…}}
//
// so this service has its own runner instead of climcp.Run.
type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    *agentError     `json:"error"`
	Warnings []string        `json:"warnings"`
}

type agentError struct {
	Code         string          `json:"code"`
	Message      string          `json:"message"`
	HumanCommand string          `json:"human_command"`
	Data         json.RawMessage `json:"-"`
}

// Error is "code: message", then the command a person can run in their own
// terminal and the partial data (e.g. per-PID results), when present.
func (e *agentError) Error() string {
	text := e.Code + ": " + e.Message
	if e.HumanCommand != "" {
		text += "\nhuman_command (사람이 Claude Code 밖의 일반 터미널에서 실행): " + e.HumanCommand
	}
	if len(e.Data) > 0 && string(e.Data) != "null" {
		text += "\ndata: " + string(e.Data)
	}
	return text
}

// run executes "bin --agent args…" and unwraps the envelope. --agent goes
// first: it is a root persistent flag and args may end with "--" paths.
func run(ctx context.Context, bin string, args []string) (json.RawMessage, []string, error) {
	cmd := exec.CommandContext(ctx, bin, append([]string{"--agent"}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()

	var env envelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		if runErr != nil {
			return nil, nil, fmt.Errorf("%s 실행 실패: %w (stderr: %s)", bin, runErr, strings.TrimSpace(stderr.String()))
		}
		return nil, nil, fmt.Errorf("%s 응답을 파싱할 수 없습니다: %w", bin, err)
	}
	if !env.OK {
		if env.Error == nil {
			return nil, env.Warnings, fmt.Errorf("%s 명령이 실패했습니다 (ok=false)", bin)
		}
		env.Error.Data = env.Data
		return nil, env.Warnings, env.Error
	}
	return env.Data, env.Warnings, nil
}

// register adds a tool that maps its input to diskman arguments. A build
// error (bad input) and a CLI failure both come back as tool errors;
// warnings follow the data as a second text block.
func register[In any](s *mcp.Server, tool *mcp.Tool, bin string, build func(In) ([]string, error)) {
	mcp.AddTool(s, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		args, err := build(in)
		var data json.RawMessage
		var warnings []string
		if err == nil {
			data, warnings, err = run(ctx, bin, args)
		}
		if err != nil {
			res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}
			res.SetError(err)
			return res, nil, nil
		}
		res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}
		if len(warnings) > 0 {
			res.Content = append(res.Content, &mcp.TextContent{Text: "warnings: " + strings.Join(warnings, "; ")})
		}
		return res, nil, nil
	})
}
