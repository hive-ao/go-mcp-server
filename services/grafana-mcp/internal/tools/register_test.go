// @author Seok Kyun. Choi.
// @since 2026-07-19
package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newFakeGrafanaCLI writes a shell script standing in for the real
// grafana-cli binary: it answers "dashboard view" with a canned success
// envelope and anything else with a structured error envelope, mirroring
// --agent --json output.
func newFakeGrafanaCLI(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "grafana-cli")
	script := `#!/bin/sh
case "$1 $2" in
  "dashboard view") echo '{"status":"success","data":{"uid":"abc123","title":"prod overview"}}' ;;
  *) echo '{"status":"error","error":{"code":404,"message":"not found"}}'; exit 4 ;;
esac
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func TestRegisterAll_ListToolsAndCallTool(t *testing.T) {
	bin := newFakeGrafanaCLI(t)

	server := mcp.NewServer(&mcp.Implementation{Name: "grafana-mcp-test", Version: "test"}, nil)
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
		const wantCount = 29 // dashboard(2) + folder(2) + datasource(2) + loki(4) + prometheus(7) + alert(5) + annotation(2) + tempo(4) + profile(1)
		if len(listResult.Tools) != wantCount {
			t.Errorf("ListTools() returned %d tools, want %d", len(listResult.Tools), wantCount)
		}
	})

	t.Run("calling a tool shells out and returns the CLI's data", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "dashboard_view",
			Arguments: map[string]any{"uid": "abc123"},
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
		if data["uid"] != "abc123" {
			t.Errorf("CallTool() data = %v, want uid=abc123", data)
		}
	})

	t.Run("a CLI-reported failure surfaces as a tool error", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "folder_list",
			Arguments: map[string]any{},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if !callResult.IsError {
			t.Errorf("CallTool() IsError = false, want true for a command-level failure")
		}
	})
}
