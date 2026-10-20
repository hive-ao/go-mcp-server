// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newFakeGitlabCLI writes a shell script standing in for the real gitlab-cli
// binary: it answers "mr view 1" with a canned success envelope and anything
// else (including "mr view 999") with a structured error envelope, mirroring
// --agent --json output.
func newFakeGitlabCLI(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "gitlab-cli")
	script := `#!/bin/sh
case "$1 $2 $3" in
  "mr view 1") echo '{"status":"success","data":{"iid":1,"title":"fix bug"}}' ;;
  "project archive grp/app") echo '{"status":"success","data":{"path_with_namespace":"grp/app","archived":true}}' ;;
  "project unarchive grp/app") echo '{"status":"success","data":{"path_with_namespace":"grp/app","archived":false}}' ;;
  *) echo '{"status":"error","error":{"code":"404","message":"not found"}}'; exit 4 ;;
esac
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func TestRegisterAll_ListToolsAndCallTool(t *testing.T) {
	bin := newFakeGitlabCLI(t)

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

	t.Run("lists the full whitelist", func(t *testing.T) {
		listResult, err := session.ListTools(ctx, nil)
		if err != nil {
			t.Fatalf("ListTools() error: %v", err)
		}
		const wantCount = 83
		if len(listResult.Tools) != wantCount {
			t.Errorf("ListTools() returned %d tools, want %d", len(listResult.Tools), wantCount)
		}
	})

	t.Run("calling a tool shells out and returns the CLI's data", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "mr_view",
			Arguments: map[string]any{"iid": 1},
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
		if data["title"] != "fix bug" {
			t.Errorf("CallTool() data[title] = %v, want %q", data["title"], "fix bug")
		}
	})

	t.Run("a CLI-reported failure surfaces as a tool error", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "mr_view",
			Arguments: map[string]any{"iid": 999},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if !callResult.IsError {
			t.Errorf("CallTool() IsError = false, want true for a not-found response")
		}
	})

	t.Run("project archive and unarchive shell out with the project path", func(t *testing.T) {
		for tool, want := range map[string]bool{"project_archive": true, "project_unarchive": false} {
			callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
				Name:      tool,
				Arguments: map[string]any{"project": "grp/app"},
			})
			if err != nil {
				t.Fatalf("CallTool(%s) error: %v", tool, err)
			}
			if callResult.IsError {
				t.Fatalf("CallTool(%s) IsError = true, want false", tool)
			}
			text, ok := callResult.Content[0].(*mcp.TextContent)
			if !ok {
				t.Fatalf("CallTool(%s) content[0] type = %T, want *mcp.TextContent", tool, callResult.Content[0])
			}
			var data map[string]any
			if err := json.Unmarshal([]byte(text.Text), &data); err != nil {
				t.Fatalf("failed to unmarshal %s result: %v", tool, err)
			}
			if data["archived"] != want {
				t.Errorf("CallTool(%s) data[archived] = %v, want %v", tool, data["archived"], want)
			}
		}
	})

	t.Run("delete tools are always refused without shelling out", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "mr_delete",
			Arguments: map[string]any{"iid": 1},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if !callResult.IsError {
			t.Fatal("CallTool() IsError = false, want true for mr_delete")
		}
		text, ok := callResult.Content[0].(*mcp.TextContent)
		if !ok {
			t.Fatalf("CallTool() content[0] type = %T, want *mcp.TextContent", callResult.Content[0])
		}
		// The fake CLI only ever answers "success" or "not found" — this
		// message can only have come from the refusal handler itself.
		if !strings.Contains(text.Text, "mr_close") {
			t.Errorf("CallTool() text = %q, want it to explain the mr_close alternative", text.Text)
		}
	})
}
