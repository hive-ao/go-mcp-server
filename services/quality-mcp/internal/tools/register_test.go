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

// newFakeQualityCLI writes a shell script standing in for quality-cli: it
// echoes its own arguments back as the success data, so tests can assert
// argument assembly.
func newFakeQualityCLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "quality-cli")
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
	server := mcp.NewServer(&mcp.Implementation{Name: "quality-mcp-test", Version: "test"}, nil)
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
	session := connect(t, newFakeQualityCLI(t))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error: %v", err)
	}
	want := map[string]bool{"coverage_summary": true, "coverage_uncovered_changes": true}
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
	session := connect(t, newFakeQualityCLI(t))

	cases := []struct {
		name string
		tool string
		in   map[string]any
		want string
	}{
		{"summary minimal", "coverage_summary", map[string]any{"path": "/repo"}, "coverage summary --path /repo"},
		{
			"summary full", "coverage_summary",
			map[string]any{"path": "/repo", "reports": []string{"a.xml", "b.out"}, "format": "jacoco", "limit": 10},
			"coverage summary --path /repo --report a.xml --report b.out --format jacoco --limit 10",
		},
		{"uncovered minimal", "coverage_uncovered_changes", map[string]any{"path": "/repo"}, "coverage uncovered --path /repo"},
		{
			"uncovered full", "coverage_uncovered_changes",
			map[string]any{"path": "/repo", "reports": []string{"cover.out"}, "base": "origin/develop", "limit": 5},
			"coverage uncovered --path /repo --report cover.out --limit 5 --base origin/develop",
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

func TestCoverageTools_RequirePath(t *testing.T) {
	session := connect(t, newFakeQualityCLI(t))
	for _, tool := range []string{"coverage_summary", "coverage_uncovered_changes"} {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: map[string]any{}})
		if err == nil && (res == nil || !res.IsError) {
			t.Errorf("%s without path must be rejected by the input schema", tool)
		}
	}
}
