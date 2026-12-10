// @author Seok Kyun. Choi.
// @since 2026-07-08
package climcp

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// newFakeCLI writes a shell script that prints body to stdout and exits with
// code, standing in for a real --agent-mode CLI binary.
func newFakeCLI(t *testing.T, body string, code int) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "fake-cli")
	script := "#!/bin/sh\ncat <<'EOF'\n" + body + "\nEOF\nexit " + strconv.Itoa(code) + "\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

// newFakeStderrCLI writes a shell script that prints body to stderr, nothing to
// stdout, and exits with code — a CLI that reports its --agent error envelope on
// standard error.
func newFakeStderrCLI(t *testing.T, body string, code int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fake-cli")
	script := "#!/bin/sh\ncat >&2 <<'EOF'\n" + body + "\nEOF\nexit " + strconv.Itoa(code) + "\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func TestRun_ErrorEnvelopeOnStderr(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantErrMsg string
		wantPrefix string
	}{
		{
			name:       "pretty-printed envelope",
			body:       "{\n  \"status\": \"error\",\n  \"error\": {\n    \"code\": \"auth\",\n    \"message\": \"no token\"\n  }\n}",
			wantErrMsg: "auth: no token",
		},
		{
			name:       "stderr that is not an envelope keeps the exit failure",
			body:       "boom",
			wantPrefix: "fake-cli",
		},
		{
			name:       "stderr JSON without a status is not an envelope",
			body:       `{"level":"warn"}`,
			wantPrefix: "fake-cli",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bin := newFakeStderrCLI(t, tt.body, 2)
			_, err := Run(context.Background(), bin, []string{"user", "me"})
			if err == nil {
				t.Fatal("Run() error = nil, want error")
			}
			if tt.wantErrMsg != "" && err.Error() != tt.wantErrMsg {
				t.Errorf("Run() error = %q, want %q", err.Error(), tt.wantErrMsg)
			}
			if tt.wantPrefix != "" && !strings.Contains(err.Error(), "실행 실패") {
				t.Errorf("Run() error = %q, want the exit failure", err.Error())
			}
		})
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		exitCode   int
		wantData   string
		wantErr    bool
		wantErrMsg string
	}{
		{
			name:     "success envelope",
			body:     `{"status":"success","data":{"iid":1,"title":"fix bug"}}`,
			exitCode: 0,
			wantData: `{"iid":1,"title":"fix bug"}`,
		},
		{
			name:       "structured error envelope",
			body:       `{"status":"error","error":{"code":"404","message":"not found"}}`,
			exitCode:   4,
			wantErr:    true,
			wantErrMsg: "404: not found",
		},
		{
			name:       "numeric error code",
			body:       `{"status":"error","error":{"code":401,"message":"unauthorized"}}`,
			exitCode:   1,
			wantErr:    true,
			wantErrMsg: "401: unauthorized",
		},
		{
			name:       "string error code",
			body:       `{"status":"error","error":{"code":"auth","message":"bad token"}}`,
			exitCode:   1,
			wantErr:    true,
			wantErrMsg: "auth: bad token",
		},
		{
			name:     "unparseable output surfaces exit code",
			body:     "not json",
			exitCode: 1,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bin := newFakeCLI(t, tt.body, tt.exitCode)

			data, err := Run(context.Background(), bin, []string{"mr", "view", "1"})

			if tt.wantErr {
				if err == nil {
					t.Fatalf("Run() error = nil, want error")
				}
				if tt.wantErrMsg != "" && err.Error() != tt.wantErrMsg {
					t.Errorf("Run() error = %q, want %q", err.Error(), tt.wantErrMsg)
				}
				return
			}

			if err != nil {
				t.Fatalf("Run() unexpected error: %v", err)
			}
			if string(data) != tt.wantData {
				t.Errorf("Run() data = %s, want %s", data, tt.wantData)
			}
		})
	}
}

func TestWithAgentFlags(t *testing.T) {
	cases := []struct{ in, want []string }{
		{[]string{"a", "b"}, []string{"a", "b", "--agent", "--json"}},
		{[]string{"a", "--", "-100", "x"}, []string{"a", "--agent", "--json", "--", "-100", "x"}},
		{nil, []string{"--agent", "--json"}},
	}
	for _, c := range cases {
		got := withAgentFlags(c.in)
		if len(got) != len(c.want) {
			t.Fatalf("withAgentFlags(%v) = %v, want %v", c.in, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("withAgentFlags(%v) = %v, want %v", c.in, got, c.want)
			}
		}
	}
}
