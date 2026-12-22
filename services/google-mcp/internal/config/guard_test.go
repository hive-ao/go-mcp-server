// @author Seok Kyun. Choi.
// @since 2026-12-22
package config

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-mcp-server/services/google-mcp/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The wrapper does not judge what may run: a command google-cli's allow list
// keeps closed comes back refused whichever way the profile connects.
func TestIrreversibleToolIsRefusedForEveryKindOfProfile(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "google-cli")
	script := `#!/bin/sh
echo "$@" >> "$0.calls"
echo '{"status":"error","error":{"code":"not_allowed","message":"gmail send is closed"}}'
exit 8
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{Name: "google-mcp", Version: "test"}, nil)
	tools.RegisterAll(server, bin)
	st, ct := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "test"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	for _, profile := range []string{"shared", "work"} {
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "gmail_send", Arguments: map[string]any{
			"profile": profile, "to": []string{"a@example.com"}, "subject": "s", "body": "b",
		}})
		if err != nil {
			t.Fatal(err)
		}
		text := ""
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				text += tc.Text
			}
		}
		if !res.IsError || !strings.Contains(text, "not_allowed") {
			t.Errorf("%s: error=%t %s", profile, res.IsError, text)
		}
		if !strings.Contains(calls(bin), "--profile "+profile+" gmail send") {
			t.Errorf("calls = %q", calls(bin))
		}
	}
}
