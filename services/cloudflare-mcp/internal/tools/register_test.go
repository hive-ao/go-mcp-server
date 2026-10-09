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

// newFakeCloudflareCLI writes a shell script standing in for cloudflare-cli: it
// echoes its own arguments back as the success data, so tests can assert
// argument assembly.
func newFakeCloudflareCLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cloudflare-cli")
	script := `#!/bin/sh
printf '{"status":"success","data":{"args":"%s"}}\n' "$*"
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "cloudflare-mcp-test", Version: "test"}, nil)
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
	session := connect(t, newFakeCloudflareCLI(t))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error: %v", err)
	}
	want := map[string]bool{
		"zone_list": true, "zone_view": true, "dns_record_list": true, "dns_record_create": true,
		"worker_list": true, "pages_project_list": true, "pages_deployment_list": true,
		"dns_record_delete": true,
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
	session := connect(t, newFakeCloudflareCLI(t))

	cases := []struct {
		name string
		tool string
		in   map[string]any
		want string
	}{
		{"zone list", "zone_list", map[string]any{}, "zone list"},
		{"zone list filtered", "zone_list", map[string]any{"name": "example.com", "limit": 10, "profile": "work"}, "zone list --name example.com --limit 10 --profile work"},
		{"zone view", "zone_view", map[string]any{"zone": "example.com"}, "zone view example.com"},
		{"dns list", "dns_record_list", map[string]any{"zone": "z1", "type": "A", "name": "www", "limit": 5}, "dns list z1 --type A --name www --limit 5"},
		{
			"dns create full", "dns_record_create",
			map[string]any{"zone": "z1", "type": "A", "name": "www", "content": "1.2.3.4", "ttl": 300, "proxied": true, "comment": "added by ai", "profile": "work"},
			"dns create z1 --type A --name www --content 1.2.3.4 --ttl 300 --proxied --comment added by ai --profile work",
		},
		{"dns create minimal", "dns_record_create", map[string]any{"zone": "z1", "type": "TXT", "name": "@", "content": "v=spf1"}, "dns create z1 --type TXT --name @ --content v=spf1"},
		{"worker list", "worker_list", map[string]any{"profile": "work"}, "worker list --profile work"},
		{"pages list", "pages_project_list", map[string]any{}, "pages list"},
		{"pages deployments", "pages_deployment_list", map[string]any{"project": "site", "limit": 3}, "pages deployments site --limit 3"},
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

func TestDNSRecordDelete_Refused(t *testing.T) {
	// A missing binary proves the stub never executes the CLI.
	session := connect(t, "/nonexistent/cloudflare-cli")
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "dns_record_delete",
		Arguments: map[string]any{"zone": "z1", "record_id": "r1"},
	})
	if err != nil {
		t.Fatalf("CallTool() error: %v", err)
	}
	if !res.IsError {
		t.Fatal("dns_record_delete must be refused")
	}
}
