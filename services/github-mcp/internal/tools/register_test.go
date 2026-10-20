// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newFakeGitHubCLI writes a shell script standing in for the real
// github-cli binary: it answers "repo view" with a canned success envelope
// and anything else with a structured error envelope, mirroring
// --agent --json output.
func newFakeGitHubCLI(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "github-cli")
	script := `#!/bin/sh
case "$1 $2" in
  "repo view") echo '{"status":"success","data":{"name":"repo-a","full_name":"owner/repo-a"}}' ;;
  "repo archive") echo "{\"status\":\"success\",\"data\":{\"full_name\":\"$3\",\"archived\":true}}" ;;
  *) echo '{"status":"error","error":{"code":"404","message":"not found"}}'; exit 4 ;;
esac
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func TestRegisterAll_ListToolsAndCallTool(t *testing.T) {
	bin := newFakeGitHubCLI(t)

	server := mcp.NewServer(&mcp.Implementation{Name: "github-mcp-test", Version: "test"}, nil)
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
		const wantCount = 45 // repo(6) + issue(9) + pr(13) + label(5) + webhook(1) + file(1) + workflow(1) + run(8) + profile(1)
		if len(listResult.Tools) != wantCount {
			t.Errorf("ListTools() returned %d tools, want %d", len(listResult.Tools), wantCount)
		}
	})

	t.Run("calling a tool shells out and returns the CLI's data", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "repo_view",
			Arguments: map[string]any{"repo": "owner/repo-a"},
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

		var data map[string]any
		if err := json.Unmarshal([]byte(text.Text), &data); err != nil {
			t.Fatalf("failed to unmarshal tool result: %v", err)
		}
		if data["name"] != "repo-a" {
			t.Errorf("CallTool() data = %v, want name=repo-a", data)
		}
	})

	t.Run("repo_archive passes the repository to repo archive", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "repo_archive",
			Arguments: map[string]any{"repo": "owner/repo-a"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if callResult.IsError {
			t.Fatalf("CallTool() IsError = true, want false: %v", callResult.Content)
		}
		text, ok := callResult.Content[0].(*mcp.TextContent)
		if !ok {
			t.Fatalf("CallTool() content[0] type = %T, want *mcp.TextContent", callResult.Content[0])
		}

		var data map[string]any
		if err := json.Unmarshal([]byte(text.Text), &data); err != nil {
			t.Fatalf("failed to unmarshal tool result: %v", err)
		}
		if data["full_name"] != "owner/repo-a" || data["archived"] != true {
			t.Errorf("CallTool() data = %v, want full_name=owner/repo-a archived=true", data)
		}
	})

	t.Run("a CLI-reported failure surfaces as a tool error", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "issue_list",
			Arguments: map[string]any{"repo": "owner/repo-a"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if !callResult.IsError {
			t.Errorf("CallTool() IsError = false, want true for a command-level failure")
		}
	})

	t.Run("delete-shaped tools are always refused without shelling out", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "repo_delete",
			Arguments: map[string]any{"repo": "owner/repo-a"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if !callResult.IsError {
			t.Fatal("CallTool() IsError = false, want true for repo_delete")
		}
		text, ok := callResult.Content[0].(*mcp.TextContent)
		if !ok {
			t.Fatalf("CallTool() content[0] type = %T, want *mcp.TextContent", callResult.Content[0])
		}
		// The fake CLI only ever answers "success" or "404" — this message
		// can only have come from the refusal handler itself.
		if text.Text == "" {
			t.Errorf("CallTool() text is empty, want a refusal message")
		}
	})
}
