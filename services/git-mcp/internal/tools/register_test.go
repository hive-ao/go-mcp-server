// @author Seok Kyun. Choi.
// @since 2026-07-13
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

// newFakeGitCLI writes a shell script standing in for the real git-cli
// binary: it answers a "status" pass-through call with a canned success
// envelope (mirroring RunAllAgent's per-repo results) and anything else
// with a structured error envelope, mirroring --agent --json output.
func newFakeGitCLI(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "git-cli")
	script := `#!/bin/sh
# git-cli only recognizes a leading "--path <dir>" (the old --baseDir is ignored).
if [ "$1" != "--path" ]; then
  echo '{"status":"error","error":{"code":"command_failed","message":"등록된 저장소가 없습니다"}}'; exit 1
fi
case "$3" in
  status) echo '{"status":"success","data":[{"repo":"repo-a","success":true,"stdout":"clean"}],"meta":{"total":1}}' ;;
  reset|clean|push) echo "{\"status\":\"error\",\"error\":{\"code\":\"not_allowed\",\"message\":\"막힘 argv: $*\"}}"; exit 1 ;;
  *) echo '{"status":"error","error":{"code":"command_failed","message":"baseDir not found"}}'; exit 1 ;;
esac
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func TestRegisterAll_ListToolsAndCallTool(t *testing.T) {
	bin := newFakeGitCLI(t)

	server := mcp.NewServer(&mcp.Implementation{Name: "git-mcp-test", Version: "test"}, nil)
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

	t.Run("lists the full whitelist", func(t *testing.T) {
		listResult, err := session.ListTools(ctx, nil)
		if err != nil {
			t.Fatalf("ListTools() error: %v", err)
		}
		const wantCount = 13 // 5 read + 4 safe write (incl. repo_clone) + 4 irreversible (git-cli allow list)
		if len(listResult.Tools) != wantCount {
			t.Errorf("ListTools() returned %d tools, want %d", len(listResult.Tools), wantCount)
		}
	})

	t.Run("calling a tool shells out and returns the CLI's data", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "repo_status",
			Arguments: map[string]any{"base_dir": "."},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if len(callResult.Content) == 0 {
			t.Fatal("CallTool() returned no content")
		}
		text, ok := callResult.Content[0].(*mcp.TextContent)
		if !ok {
			t.Fatalf("CallTool() content[0] type = %T, want *mcp.TextContent", callResult.Content[0])
		}

		var data []map[string]any
		if err := json.Unmarshal([]byte(text.Text), &data); err != nil {
			t.Fatalf("failed to unmarshal tool result: %v", err)
		}
		if len(data) != 1 || data[0]["repo"] != "repo-a" || data[0]["success"] != true {
			t.Errorf("CallTool() data = %v, want [{repo:repo-a success:true ...}]", data)
		}
	})

	t.Run("a CLI-reported failure surfaces as a tool error", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "repo_log",
			Arguments: map[string]any{"base_dir": "."},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if !callResult.IsError {
			t.Errorf("CallTool() IsError = false, want true for a command-level failure")
		}
	})

	t.Run("irreversible tools call git-cli with --path; git-cli's allow list decides", func(t *testing.T) {
		for _, c := range []struct {
			tool string
			args map[string]any
			want string
		}{
			{"repo_reset_hard", map[string]any{"base_dir": ".", "ref": "HEAD~1"}, "--path . reset --hard HEAD~1"},
			{"repo_clean_force", map[string]any{"base_dir": ".", "directories": true}, "--path . clean -fd"},
			{"repo_push_force", map[string]any{"base_dir": ".", "remote": "origin", "branch": "feat", "lease": true}, "--path . push --force-with-lease origin feat"},
			{"repo_push_delete", map[string]any{"base_dir": ".", "remote": "origin", "branch": "old"}, "--path . push origin --delete old"},
		} {
			res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: c.tool, Arguments: c.args})
			if err != nil {
				t.Fatalf("%s: CallTool() error: %v", c.tool, err)
			}
			text := res.Content[0].(*mcp.TextContent).Text
			if !res.IsError || !strings.Contains(text, "not_allowed") || !strings.Contains(text, c.want) {
				t.Errorf("%s: IsError=%v text=%q, want git-cli not_allowed for %q", c.tool, res.IsError, text, c.want)
			}
		}
	})
}

// TestRegisterAll_RealGitCLI exercises repo_status against the actual
// installed git-cli binary (skipped if not on PATH) instead of the fake
// script above — this is the only test that verifies git-cli's real
// --agent --json envelope shape matches what the tool expects, catching
// argument-ordering mistakes the fake CLI can't.
func TestRegisterAll_RealGitCLI(t *testing.T) {
	bin, err := exec.LookPath("git-cli")
	if err != nil {
		t.Skip("git-cli not found on PATH, skipping real-binary integration test")
	}

	repo := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "test"},
		{"commit", "-q", "--allow-empty", "-m", "initial"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "git-mcp-test", Version: "test"}, nil)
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

	callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "repo_status",
		Arguments: map[string]any{"base_dir": repo},
	})
	if err != nil {
		t.Fatalf("CallTool() error: %v", err)
	}
	if callResult.IsError {
		text, _ := callResult.Content[0].(*mcp.TextContent)
		t.Fatalf("CallTool() IsError = true, want false; content: %v", text)
	}

	var data []map[string]any
	text, ok := callResult.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("CallTool() content[0] type = %T, want *mcp.TextContent", callResult.Content[0])
	}
	if err := json.Unmarshal([]byte(text.Text), &data); err != nil {
		t.Fatalf("failed to unmarshal tool result: %v\n%s", err, text.Text)
	}
	if len(data) != 1 || data[0]["success"] != true {
		t.Errorf("CallTool() data = %v, want a single repo result with success:true", data)
	}
}
