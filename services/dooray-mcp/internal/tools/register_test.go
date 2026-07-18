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

// newFakeDoorayCLI writes a shell script standing in for the real
// dooray-cli binary: "post get 1" returns a canned success envelope, "post
// create" echoes back the temp markdown file's content (to verify
// RegisterCLIToolWithTempFile wrote it correctly), and anything else returns
// a structured error envelope — mirroring --agent --json output.
func newFakeDoorayCLI(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "dooray-cli")
	script := `#!/bin/sh
case "$1 $2 $3" in
  "post get 1") echo '{"status":"success","data":{"taskNumber":"1","subject":"hello"}}' ;;
  *)
    if [ "$1 $2" = "post create" ]; then
      last=""
      for arg in "$@"; do
        case "$arg" in
          --project|--agent|--json) ;;
          *) last="$arg" ;;
        esac
      done
      content=$(cat "$last" | tr '\n' ' ')
      echo "{\"status\":\"success\",\"data\":{\"postId\":\"P1\",\"content\":\"$content\"}}"
    else
      echo '{"status":"error","error":{"code":"404","message":"not found"}}'
      exit 4
    fi
    ;;
esac
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func TestRegisterAll_ListToolsAndCallTool(t *testing.T) {
	bin := newFakeDoorayCLI(t)

	server := mcp.NewServer(&mcp.Implementation{Name: "dooray-mcp-test", Version: "test"}, nil)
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
		const wantCount = 34
		if len(listResult.Tools) != wantCount {
			t.Errorf("ListTools() returned %d tools, want %d", len(listResult.Tools), wantCount)
		}
	})

	t.Run("a plain tool shells out and returns the CLI's data", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "post_get",
			Arguments: map[string]any{"project": "PROJ", "id": "1"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		text := firstText(t, callResult)
		var data map[string]any
		if err := json.Unmarshal([]byte(text), &data); err != nil {
			t.Fatalf("failed to unmarshal tool result: %v", err)
		}
		if data["subject"] != "hello" {
			t.Errorf("CallTool() data[subject] = %v, want %q", data["subject"], "hello")
		}
	})

	t.Run("a temp-file-backed tool writes the rendered markdown", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name: "post_create",
			Arguments: map[string]any{
				"project": "PROJ",
				"subject": "새 업무",
				"body":    "본문 내용",
			},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		text := firstText(t, callResult)
		if !strings.Contains(text, "새 업무") || !strings.Contains(text, "본문 내용") {
			t.Errorf("CallTool() data = %s, want it to contain the rendered subject and body", text)
		}
	})

	t.Run("delete tools are always refused without shelling out", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "post_delete",
			Arguments: map[string]any{"project": "PROJ", "id": "1"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if !callResult.IsError {
			t.Fatal("CallTool() IsError = false, want true for post_delete")
		}
		text := firstText(t, callResult)
		// The fake CLI only ever answers "success" or "not found" — this
		// message can only have come from the refusal handler itself.
		if !strings.Contains(text, "post_done") {
			t.Errorf("CallTool() text = %q, want it to explain the post_done alternative", text)
		}
	})
}

func firstText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	if len(result.Content) == 0 {
		t.Fatal("CallTool() returned no content")
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("CallTool() content[0] type = %T, want *mcp.TextContent", result.Content[0])
	}
	return text.Text
}
