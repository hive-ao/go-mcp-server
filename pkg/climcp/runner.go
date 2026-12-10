// @author Seok Kyun. Choi.
// @since 2026-07-08
package climcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
)

// AgentError is the structured error a CLI's --agent mode returns on failure.
type AgentError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// UnmarshalJSON accepts "code" as either a string ("auth") or a number (401),
// since CLIs differ; the number is normalized to its decimal string.
func (e *AgentError) UnmarshalJSON(b []byte) error {
	var raw struct {
		Code    json.RawMessage `json:"code"`
		Message string          `json:"message"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	e.Message = raw.Message
	e.Code = ""
	if len(raw.Code) == 0 || string(raw.Code) == "null" {
		return nil
	}
	if raw.Code[0] == '"' {
		return json.Unmarshal(raw.Code, &e.Code)
	}
	var n json.Number
	if err := json.Unmarshal(raw.Code, &n); err != nil {
		return fmt.Errorf("agent error code must be string or number: %w", err)
	}
	e.Code = n.String()
	return nil
}

// Error implements the error interface.
func (e *AgentError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// agentEnvelope mirrors the JSON envelope a CLI's --agent mode emits on stdout.
type agentEnvelope struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data,omitempty"`
	Error  *AgentError     `json:"error,omitempty"`
}

// Run executes bin with args plus "--agent" "--json", and parses the CLI's
// agent-mode response envelope. It returns the envelope's data payload on
// success, or an *AgentError when the CLI reports a structured failure.
func Run(ctx context.Context, bin string, args []string) (json.RawMessage, error) {
	full := withAgentFlags(args)

	cmd := exec.CommandContext(ctx, bin, full...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()

	var env agentEnvelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		// A CLI may write its error envelope to standard error (notion-cli,
		// brave-cli): stdout is then empty and the envelope is on stderr.
		var fromStderr agentEnvelope
		if json.Unmarshal(stderr.Bytes(), &fromStderr) == nil && fromStderr.Status != "" {
			env = fromStderr
		} else if runErr != nil {
			return nil, fmt.Errorf("%s 실행 실패: %w (stderr: %s)", bin, runErr, stderr.String())
		} else {
			return nil, fmt.Errorf("%s 응답을 파싱할 수 없습니다: %w", bin, err)
		}
	}

	if env.Status == "error" {
		if env.Error != nil {
			return nil, env.Error
		}
		return nil, fmt.Errorf("%s 명령이 실패했습니다 (status=error)", bin)
	}

	return env.Data, nil
}

// withAgentFlags appends "--agent" "--json" to args. When args has a "--"
// terminator (used so a positional such as a negative chat id is not read as
// a flag) the flags go before it, otherwise the CLI would take them as
// positionals.
func withAgentFlags(args []string) []string {
	for i, a := range args {
		if a == "--" {
			full := append([]string{}, args[:i]...)
			full = append(full, "--agent", "--json")
			return append(full, args[i:]...)
		}
	}
	return append(append([]string{}, args...), "--agent", "--json")
}
