// @author Seok Kyun. Choi.
// @since 2026-10-10
package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newFakeSonarCLI writes a shell script standing in for sonar-cli: it echoes its
// own arguments back as the success data, so tests can assert argument assembly.
func newFakeSonarCLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sonar-cli")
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
	server := mcp.NewServer(&mcp.Implementation{Name: "sonarqube-mcp-test", Version: "test"}, nil)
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
	session := connect(t, newFakeSonarCLI(t))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error: %v", err)
	}
	want := map[string]bool{
		"project_list": true, "quality_gate_status": true, "issue_list": true, "measures": true,
		"coverage_files": true, "uncovered_lines": true, "rule_view": true,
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
	session := connect(t, newFakeSonarCLI(t))

	cases := []struct {
		name string
		tool string
		in   map[string]any
		want string
	}{
		{"project list", "project_list", map[string]any{}, "project list"},
		{"project list full", "project_list", map[string]any{"profile": "cloud", "query": "api", "limit": 10}, "project list --profile cloud --query api --limit 10"},
		{"gate default", "quality_gate_status", map[string]any{"project": "p"}, "qualitygate status p"},
		{
			"gate pr with profile", "quality_gate_status",
			map[string]any{"project": "p", "profile": "local", "pull_request": "42"},
			"qualitygate status p --profile local --pull-request 42",
		},
		{
			"issues defaults to new code and high severity", "issue_list", map[string]any{"project": "p"},
			"issue list p --new-code --severity HIGH,BLOCKER,CRITICAL",
		},
		{
			"issues widened", "issue_list",
			map[string]any{"project": "p", "new_code": false, "severity": "ALL", "type": "BUG", "file": "src/A.java", "limit": 200, "branch": "dev"},
			"issue list p --branch dev --type BUG --file src/A.java --limit 200",
		},
		{
			"issues explicit severity", "issue_list", map[string]any{"project": "p", "severity": "MEDIUM,HIGH"},
			"issue list p --new-code --severity MEDIUM,HIGH",
		},
		{"measures default", "measures", map[string]any{"project": "p"}, "measure get p"},
		{
			"measures metrics", "measures", map[string]any{"project": "p", "metrics": []string{"coverage", "bugs"}, "profile": "x"},
			"measure get p --profile x --metrics coverage,bugs",
		},
		{"coverage files default", "coverage_files", map[string]any{"project": "p"}, "coverage files p --new-code"},
		{
			"coverage files overall", "coverage_files", map[string]any{"project": "p", "new_code": false, "limit": 5},
			"coverage files p --limit 5",
		},
		{
			"uncovered lines", "uncovered_lines", map[string]any{"file_key": "p:src/A.java", "from": 10, "to": 40, "pull_request": "7"},
			"coverage lines p:src/A.java --pull-request 7 --from 10 --to 40",
		},
		{"rule view", "rule_view", map[string]any{"rule": "java:S1481", "profile": "cloud"}, "rule view java:S1481 --profile cloud"},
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
