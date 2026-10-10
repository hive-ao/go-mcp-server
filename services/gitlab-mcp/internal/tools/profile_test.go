// @author Seok Kyun. Choi.
// @since 2026-10-10
package tools

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newEchoGitlabCLI writes a fake gitlab-cli that returns its own argv as the
// envelope's data, so a test can see exactly which arguments were passed.
func newEchoGitlabCLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "gitlab-cli")
	script := `#!/bin/sh
printf '{"status":"ok","data":{"argv":"%s"}}\n' "$*"
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "gitlab-mcp-test", Version: "test"}, nil)
	RegisterAll(server, bin)
	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, t1, nil); err != nil {
		t.Fatalf("server.Connect() error: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	session, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatalf("client.Connect() error: %v", err)
	}
	return session
}

func callText(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) string {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%s) error: %v", name, err)
	}
	if res.IsError || len(res.Content) == 0 {
		t.Fatalf("CallTool(%s) failed: %+v", name, res)
	}
	return res.Content[0].(*mcp.TextContent).Text
}

func TestProfileInputBecomesGlobalFlag(t *testing.T) {
	session := connect(t, newEchoGitlabCLI(t))

	tests := []struct {
		name string
		tool string
		args map[string]any
		want string
	}{
		{"with profile goes first", "mr_view", map[string]any{"iid": 1, "profile": "work"}, "--profile work mr view 1 "},
		{"without profile adds nothing", "mr_view", map[string]any{"iid": 1}, "mr view 1 --agent --json"},
		{"empty profile adds nothing", "mr_view", map[string]any{"iid": 1, "profile": ""}, "mr view 1 --agent --json"},
		{"profile_list wraps config profile list", "profile_list", map[string]any{}, "config profile list --agent --json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := callText(t, session, tt.tool, tt.args)
			var data struct{ Argv string }
			if err := json.Unmarshal([]byte(text), &data); err != nil {
				t.Fatalf("unmarshal %q: %v", text, err)
			}
			if !strings.Contains(data.Argv, tt.want) {
				t.Errorf("argv = %q, want it to contain %q", data.Argv, tt.want)
			}
			if tt.name == "without profile adds nothing" || tt.name == "empty profile adds nothing" {
				if strings.Contains(data.Argv, "--profile") {
					t.Errorf("argv = %q, must not contain --profile", data.Argv)
				}
			}
		})
	}
}

func TestEveryCLIToolTakesProfile(t *testing.T) {
	session := connect(t, newEchoGitlabCLI(t))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error: %v", err)
	}
	for _, tool := range res.Tools {
		if strings.HasSuffix(tool.Name, "_delete") || tool.Name == "profile_list" {
			continue
		}
		b, _ := json.Marshal(tool.InputSchema)
		if !strings.Contains(string(b), `"profile"`) {
			t.Errorf("tool %s has no profile input", tool.Name)
		}
	}
}

// TestRealCLIProfileList runs the real gitlab-cli (from GITLAB_MCP_CLI_BIN or
// PATH) against a throwaway HOME with two profiles. It skips when the binary
// is missing or predates `config profile list`.
func TestRealCLIProfileList(t *testing.T) {
	bin := os.Getenv("GITLAB_MCP_CLI_BIN")
	if bin == "" {
		p, err := exec.LookPath("gitlab-cli")
		if err != nil {
			t.Skip("gitlab-cli not in PATH")
		}
		bin = p
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfgDir := filepath.Join(home, ".gitlab-cli")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := "default:\n  profile: work\nprofiles:\n  work:\n    host: https://gitlab.work.test\n    token: secret-work\n  oss:\n    host: https://gitlab.com\n    token: secret-oss\n"
	if err := os.WriteFile(filepath.Join(cfgDir, "config.yaml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(bin, "config", "profile", "list", "--agent", "--json").CombinedOutput(); err != nil {
		t.Skipf("gitlab-cli lacks `config profile list`: %s", out)
	}

	session := connect(t, bin)
	text := callText(t, session, "profile_list", map[string]any{})
	for _, want := range []string{"work", "oss", "gitlab.work.test"} {
		if !strings.Contains(text, want) {
			t.Errorf("profile_list = %s, want it to contain %q", text, want)
		}
	}
	if strings.Contains(text, "secret") {
		t.Errorf("profile_list leaked a token: %s", text)
	}
}
