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
	full := append(append([]string{}, args...), "--agent", "--json")

	cmd := exec.CommandContext(ctx, bin, full...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()

	var env agentEnvelope
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		if runErr != nil {
			return nil, fmt.Errorf("%s 실행 실패: %w (stderr: %s)", bin, runErr, stderr.String())
		}
		return nil, fmt.Errorf("%s 응답을 파싱할 수 없습니다: %w", bin, err)
	}

	if env.Status == "error" {
		if env.Error != nil {
			return nil, env.Error
		}
		return nil, fmt.Errorf("%s 명령이 실패했습니다 (status=error)", bin)
	}

	return env.Data, nil
}
