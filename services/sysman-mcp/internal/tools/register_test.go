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
	server := mcp.NewServer(&mcp.Implementation{Name: "sysman-mcp-test", Version: "test"}, nil)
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

// fakeCLI echoes its argv as data; "stop locked" answers like sudo -n
// asking for a password.
func fakeCLI(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "sysman")
	script := `#!/bin/sh
if [ "$1 $2" = "stop locked" ]; then
  echo '{"status":"error","error":{"code":"permission","message":"sudo가 암호를 요구합니다"}}'; exit 4
fi
printf '{"status":"success","data":{"argv":"%s"}}\n' "$*"
`
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func call(t *testing.T, s *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res.Content[0].(*mcp.TextContent).Text, res.IsError
}

func TestTools(t *testing.T) {
	s := connect(t, fakeCLI(t))
	list, err := s.ListTools(context.Background(), nil)
	if err != nil || len(list.Tools) != 5 {
		t.Fatalf("tools = %+v err=%v", list, err)
	}
	cases := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"service_status", map[string]any{}, "status --agent --json"},
		{"service_status", map[string]any{"services": []string{"nginx", "app"}, "cmdline": true}, "status nginx app --cmdline --agent --json"},
		{"service_status", map[string]any{"config": "/etc/sysman.yaml"}, "status --config /etc/sysman.yaml --agent --json"},
		{"service_logs", map[string]any{"service": "nginx", "lines": 100, "all": true}, "logs nginx -n 100 --all --agent --json"},
		{"service_restart", map[string]any{"services": []string{"nginx"}}, "restart nginx --agent --json"},
		{"service_start", map[string]any{"services": []string{"a", "b"}}, "start a b --agent --json"},
	}
	for _, c := range cases {
		got, isErr := call(t, s, c.tool, c.args)
		if isErr || !strings.Contains(got, `"argv":"`+c.want+`"`) {
			t.Errorf("%s %v: %s", c.tool, c.args, got)
		}
	}
	got, isErr := call(t, s, "service_stop", map[string]any{"services": []string{"locked"}})
	if !isErr || !strings.Contains(got, "permission") {
		t.Errorf("permission error must come back as a tool error: %s", got)
	}
}
