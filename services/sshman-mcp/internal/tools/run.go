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

// agentArgs puts the agent flags FIRST. climcp.Run appends them last, but
// "tunnel add <name> -- <ssh-args…>" ends in free-form ssh arguments: flags
// appended there would become ssh arguments, and sshman (which stops looking
// for --agent at "--") would not even run in agent mode.
func agentArgs(args []string) []string {
	return append([]string{"--agent", "--json"}, args...)
}

// cliError is sshman's --agent error: "code: message", then the command a
// person can run in their own terminal when there is one.
type cliError struct {
	Code         string
	Message      string
	HumanCommand string
}

func (e *cliError) Error() string {
	text := e.Code + ": " + e.Message
	if e.HumanCommand != "" {
		text += "\nhuman_command (사람이 Claude Code 밖의 일반 터미널에서 실행): " + e.HumanCommand
	}
	return text
}

// run executes "bin --agent --json args…" and unwraps sshman's envelope.
func run(ctx context.Context, bin string, args []string) (json.RawMessage, error) {
	cmd := exec.CommandContext(ctx, bin, agentArgs(args)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()

	var env struct {
		Status string          `json:"status"`
		Data   json.RawMessage `json:"data"`
		Error  *struct {
			Code         string `json:"code"`
			Message      string `json:"message"`
			HumanCommand string `json:"human_command"`
		} `json:"error"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		if runErr != nil {
			return nil, fmt.Errorf("%s 실행 실패: %w (stderr: %s)", bin, runErr, strings.TrimSpace(stderr.String()))
		}
		return nil, fmt.Errorf("%s 응답을 파싱할 수 없습니다: %w", bin, err)
	}
	if env.Status == "error" {
		if env.Error == nil {
			return nil, fmt.Errorf("%s 명령이 실패했습니다 (status=error)", bin)
		}
		return nil, &cliError{Code: env.Error.Code, Message: env.Error.Message, HumanCommand: env.Error.HumanCommand}
	}
	return env.Data, nil
}

// register adds a tool that maps its input to sshman arguments. A build
// error (bad input) and a CLI failure both come back as tool errors.
func register[In any](s *mcp.Server, tool *mcp.Tool, bin string, build func(In) ([]string, error)) {
	mcp.AddTool(s, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		args, err := build(in)
		var data json.RawMessage
		if err == nil {
			data, err = run(ctx, bin, args)
		}
		if err != nil {
			res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}
			res.SetError(err)
			return res, nil, nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}, nil, nil
	})
}
