// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newFakeGA4CLI writes a shell script standing in for ga4-cli: it echoes its
// own arguments back as the success data, so tests can assert argument assembly.
func newFakeGA4CLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ga4-cli")
	script := `#!/bin/sh
case "$1" in
  fail) echo '{"status":"error","error":{"code":"auth","message":"denied"}}'; exit 2 ;;
esac
printf '{"status":"success","data":{"args":"%s"}}\n' "$*"
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "ga4-mcp-test", Version: "test"}, nil)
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

func TestRegisterAll_ListTools(t *testing.T) {
	session := connect(t, newFakeGA4CLI(t))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error: %v", err)
	}
	want := map[string]bool{
		"account_summaries": true, "property_view": true, "metadata": true,
		"report_run": true, "realtime_report": true, "compatibility_check": true,
		"profile_list": true,
	}
	if len(res.Tools) != len(want) {
		t.Errorf("ListTools() returned %d tools, want %d", len(res.Tools), len(want))
	}
	for _, tl := range res.Tools {
		if !want[tl.Name] {
			t.Errorf("unexpected tool %q", tl.Name)
		}
	}
}

func TestRegisterAll_ArgumentAssembly(t *testing.T) {
	session := connect(t, newFakeGA4CLI(t))

	cases := []struct {
		name string
		tool string
		in   map[string]any
		want string
	}{
		{"account summaries", "account_summaries", map[string]any{}, "account summaries"},
		{"property view default", "property_view", map[string]any{}, "property view"},
		{"property view explicit", "property_view", map[string]any{"property": "properties/1"}, "property view properties/1"},
		{"metadata filtered", "metadata", map[string]any{"query": "session", "kind": "metric"}, "metadata --query session --kind metric"},
		{
			"report run full", "report_run",
			map[string]any{
				"property": "123", "metrics": []string{"sessions", "activeUsers"}, "dimensions": []string{"country"},
				"start": "30daysAgo", "end": "yesterday", "filters": []string{"country==South Korea", "city=^Se"},
				"order_by": []string{"sessions:desc"}, "limit": 20,
			},
			"report run --property 123 --metrics sessions,activeUsers --dimensions country --start 30daysAgo --end yesterday --filter country==South Korea --filter city=^Se --order-by sessions:desc --limit 20",
		},
		{"report run minimal", "report_run", map[string]any{"metrics": []string{"sessions"}}, "report run --metrics sessions"},
		{
			"realtime", "realtime_report",
			map[string]any{"metrics": []string{"activeUsers"}, "dimensions": []string{"country"}, "minutes": 5},
			"report realtime --metrics activeUsers --dimensions country --minutes 5",
		},
		{
			"compatibility", "compatibility_check",
			map[string]any{"metrics": []string{"sessions"}, "dimensions": []string{"country", "eventName"}},
			"report compatibility --metrics sessions --dimensions country,eventName",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: c.tool, Arguments: c.in})
			if err != nil {
				t.Fatalf("CallTool() error: %v", err)
			}
			if res.IsError || len(res.Content) == 0 {
				t.Fatalf("CallTool() failed: %+v", res)
			}
			text, ok := res.Content[0].(*mcp.TextContent)
			if !ok {
				t.Fatalf("content[0] type = %T", res.Content[0])
			}
			var data map[string]any
			if err := json.Unmarshal([]byte(text.Text), &data); err != nil {
				t.Fatalf("unmarshal %q: %v", text.Text, err)
			}
			if got := data["args"]; got != c.want+" --agent --json" {
				t.Errorf("args = %q, want %q", got, c.want+" --agent --json")
			}
		})
	}
}
