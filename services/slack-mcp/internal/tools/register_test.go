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

// newArgEchoCLI writes a fake slack-cli that returns its own arguments as
// the success payload, so tests can assert how a tool assembles CLI args.
func newArgEchoCLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "slack-cli")
	script := `#!/bin/sh
printf '{"status":"success","data":{"args":"%s"}}' "$*"
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func TestTools_ArgAssembly(t *testing.T) {
	server := mcp.NewServer(&mcp.Implementation{Name: "slack-mcp-test", Version: "test"}, nil)
	RegisterAll(server, newArgEchoCLI(t))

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

	cases := []struct {
		name string
		tool string
		in   map[string]any
		want string
	}{
		{"message_list defaults truncate to 500", "message_list",
			map[string]any{"channel": "#general"},
			"message list #general --max-chars 500"},
		{"message_list passes every filter", "message_list",
			map[string]any{"channel": "general", "limit": 5, "oldest": "2h", "latest": "1h", "query": "배포", "threads_only": true, "max_chars": 0},
			"message list general --limit 5 --oldest 2h --latest 1h --query 배포 --threads-only --max-chars 0"},
		{"thread_view defaults leave limit to the CLI", "thread_view",
			map[string]any{"channel": "C123", "thread_ts": "111.222"},
			"thread view C123 111.222 --max-chars 500"},
		{"thread_view passes limit latest max_chars", "thread_view",
			map[string]any{"channel": "C123", "thread_ts": "111.222", "limit": 3, "latest": "333.444", "max_chars": 200},
			"thread view C123 111.222 --limit 3 --latest 333.444 --max-chars 200"},
		{"thread_view limit 0 means all", "thread_view",
			map[string]any{"channel": "C123", "thread_ts": "111.222", "limit": 0},
			"thread view C123 111.222 --limit 0 --max-chars 500"},
		{"channel_list passes query and limit", "channel_list",
			map[string]any{"query": "dev", "limit": 10},
			"channel list --query dev --limit 10"},
		{"profile still goes first", "thread_view",
			map[string]any{"profile": "work", "channel": "#ops", "thread_ts": "1.0", "limit": 5},
			"--profile work thread view #ops 1.0 --limit 5 --max-chars 500"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tc.tool, Arguments: tc.in})
			if err != nil {
				t.Fatalf("CallTool() error: %v", err)
			}
			if res.IsError {
				t.Fatalf("CallTool() IsError = true: %v", res.Content)
			}
			text, ok := res.Content[0].(*mcp.TextContent)
			if !ok {
				t.Fatalf("content[0] type = %T, want *mcp.TextContent", res.Content[0])
			}
			var data map[string]string
			if err := json.Unmarshal([]byte(text.Text), &data); err != nil {
				t.Fatalf("failed to unmarshal %q: %v", text.Text, err)
			}
			if data["args"] != tc.want+" --agent --json" {
				t.Errorf("args = %q, want %q (+ --agent --json)", data["args"], tc.want)
			}
		})
	}
}
