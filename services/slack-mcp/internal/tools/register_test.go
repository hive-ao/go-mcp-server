// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newFakeSlackCLI writes a shell script standing in for the real
// slack-cli binary: it answers "channel view" with a canned success
// envelope and anything else with a structured error envelope, mirroring
// --agent --json output.
func newFakeSlackCLI(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "slack-cli")
	script := `#!/bin/sh
case "$1 $2" in
  "channel view") echo '{"status":"success","data":{"id":"C123","name":"general"}}' ;;
  *) echo '{"status":"error","error":{"code":"error","message":"invalid_auth"}}'; exit 1 ;;
esac
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func TestRegisterAll_ListToolsAndCallTool(t *testing.T) {
	bin := newFakeSlackCLI(t)

	server := mcp.NewServer(&mcp.Implementation{Name: "slack-mcp-test", Version: "test"}, nil)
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
		const wantCount = 13 // channel(3) + message(4) + thread(1) + user(2) + dm(1) + profile(1) + delete(1)
		if len(listResult.Tools) != wantCount {
			t.Errorf("ListTools() returned %d tools, want %d", len(listResult.Tools), wantCount)
		}
	})

	t.Run("calling a tool shells out and returns the CLI's data", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "channel_view",
			Arguments: map[string]any{"id": "C123"},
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
		if data["id"] != "C123" {
			t.Errorf("CallTool() data = %v, want id=C123", data)
		}
	})

	t.Run("a CLI-reported failure surfaces as a tool error", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "channel_list",
			Arguments: map[string]any{},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if !callResult.IsError {
			t.Errorf("CallTool() IsError = false, want true for a command-level failure")
		}
	})

	t.Run("message_delete always refuses without touching the CLI", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "message_delete",
			Arguments: map[string]any{"channel": "C123", "timestamp": "111.222"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if !callResult.IsError {
			t.Fatal("CallTool() IsError = false, want true for message_delete")
		}
		text, ok := callResult.Content[0].(*mcp.TextContent)
		if !ok {
			t.Fatalf("CallTool() content[0] type = %T, want *mcp.TextContent", callResult.Content[0])
		}
		if text.Text == "" {
			t.Error("CallTool() refusal message is empty")
		}
	})
}
