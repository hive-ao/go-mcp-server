package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "diskman-mcp-test", Version: "test"}, nil)
	RegisterAll(server, bin)
	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, t1, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "test"}, nil).Connect(ctx, t2, nil)
	if err != nil {
		t.Fatal(err)
	}
	return session
}

// fakeCLI answers like diskman --agent: clean --yes is refused with a
// human command, mem kill without --dry-run is not_allowed, anything else
// echoes argv with a warning.
func fakeCLI(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "diskman")
	script := `#!/bin/sh
case "$*" in
  "--agent clean --yes"*) echo '{"ok":false,"error":{"code":"refused","message":"에이전트 모드에서는 삭제하지 않습니다","human_command":"diskman clean --yes --only trash"}}'; exit 4 ;;
  "--agent mem kill"*--dry-run*) ;;
  "--agent mem kill"*) echo '{"ok":false,"error":{"code":"not_allowed","message":"diskman mem kill은 기본으로 막혀 있습니다","human_command":"diskman mem kill 42"}}'; exit 4 ;;
esac
printf '{"ok":true,"data":{"argv":"%s"},"warnings":["w1"]}\n' "$*"
`
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func call(t *testing.T, s *mcp.ClientSession, name string, args map[string]any) (*mcp.CallToolResult, string) {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res, res.Content[0].(*mcp.TextContent).Text
}

func TestTools(t *testing.T) {
	s := connect(t, fakeCLI(t))
	list, err := s.ListTools(context.Background(), nil)
	if err != nil || len(list.Tools) != 5 {
		t.Fatalf("tools = %+v err=%v", list, err)
	}
	for _, tl := range list.Tools {
		if strings.Contains(tl.Description, "macOS only") {
			t.Errorf("%s description must not say macOS only: %s", tl.Name, tl.Description)
		}
	}
	cases := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"disk_usage", map[string]any{}, "--agent"},
		{"disk_usage", map[string]any{"paths": []string{"/tmp", "-x"}, "depth": 2, "threshold": 0.1, "top": 5, "no_volume": true},
			"--agent --depth 2 --threshold 0.1 --top 5 --no-volume -- /tmp -x"},
		{"clean_list", map[string]any{"discover": true, "only": []string{"a", "b"}}, "--agent clean --discover --only a,b"},
		{"mem_usage", map[string]any{"top": 3, "pids": true, "sample": 5}, "--agent mem --top 3 --pids --sample 5"},
		{"mem_kill", map[string]any{"pids": []int{42}, "dry_run": true}, "--agent mem kill --dry-run 42"},
	}
	for _, c := range cases {
		res, got := call(t, s, c.tool, c.args)
		if res.IsError || !strings.Contains(got, `"argv":"`+c.want+`"`) {
			t.Errorf("%s %v: %s", c.tool, c.args, got)
		}
		if len(res.Content) != 2 || !strings.Contains(res.Content[1].(*mcp.TextContent).Text, "w1") {
			t.Errorf("%s: warnings not passed on", c.tool)
		}
	}

	res, got := call(t, s, "clean_delete", map[string]any{"only": []string{"trash"}})
	if !res.IsError || !strings.Contains(got, "refused") || !strings.Contains(got, "diskman clean --yes --only trash") {
		t.Errorf("clean_delete must relay the refusal and human command: %s", got)
	}
	res, got = call(t, s, "mem_kill", map[string]any{"pids": []int{42}})
	if !res.IsError || !strings.Contains(got, "not_allowed") || !strings.Contains(got, "diskman mem kill 42") {
		t.Errorf("mem_kill must relay not_allowed: %s", got)
	}
	for _, bad := range []map[string]any{{}, {"pids": []int{1}}} {
		if res, _ := call(t, s, "mem_kill", bad); !res.IsError {
			t.Errorf("mem_kill %v must be rejected before calling diskman", bad)
		}
	}
	if res, _ := call(t, s, "clean_delete", map[string]any{"only": []string{}}); !res.IsError {
		t.Error("clean_delete without only must be rejected")
	}
}
