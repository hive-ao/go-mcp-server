// @author Seok Kyun. Choi.
// @since 2026-07-08
package climcp

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestRegisterRefusedTool(t *testing.T) {
	const message = "삭제는 지원하지 않습니다: 사람이 직접 웹 UI에서 삭제하세요"

	server := mcp.NewServer(&mcp.Implementation{Name: "refused-tool-test", Version: "test"}, nil)
	RegisterRefusedTool[struct{}](server, &mcp.Tool{
		Name:        "resource_delete",
		Description: "delete a resource (always refused)",
	}, message)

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
		Name:      "resource_delete",
		Arguments: map[string]any{},
	})
	if err != nil {
		t.Fatalf("CallTool() error: %v", err)
	}

	if !callResult.IsError {
		t.Error("CallTool() IsError = false, want true")
	}
	if len(callResult.Content) == 0 {
		t.Fatal("CallTool() returned no content")
	}
	text, ok := callResult.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("CallTool() content[0] type = %T, want *mcp.TextContent", callResult.Content[0])
	}
	if text.Text != message {
		t.Errorf("CallTool() text = %q, want %q", text.Text, message)
	}
}
