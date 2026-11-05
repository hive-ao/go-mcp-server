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
	server := mcp.NewServer(&mcp.Implementation{Name: "mariadb-mcp-test", Version: "test"}, nil)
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

func fakeCLI(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "mariadb-cli")
	script := `#!/bin/sh
case "$3" in
  DROP*) echo '{"status":"error","error":{"code":"blocked","message":"query DROP는 기본으로 막혀 있습니다"}}'; exit 2 ;;
  *) printf '{"status":"success","data":{"argv":"%s"}}\n' "$*" ;;
esac
`
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestQueryTool(t *testing.T) {
	session := connect(t, fakeCLI(t))
	ctx := context.Background()
	list, err := session.ListTools(ctx, nil)
	if err != nil || len(list.Tools) != 1 || list.Tools[0].Name != "query" {
		t.Fatalf("tools = %+v err=%v", list, err)
	}

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "query", Arguments: map[string]any{
		"sql": "SELECT 1", "host": "db", "port": 3307, "user": "u", "database": "d", "timeout": "5s",
	}})
	if err != nil || res.IsError {
		t.Fatalf("err=%v res=%+v", err, res)
	}
	got := res.Content[0].(*mcp.TextContent).Text
	if !strings.Contains(got, "query --sql SELECT 1 --host db --port 3307 --user u --database d --timeout 5s --agent --json") {
		t.Errorf("argv = %s", got)
	}

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "query", Arguments: map[string]any{"sql": "DROP TABLE t"}})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError || !strings.Contains(res.Content[0].(*mcp.TextContent).Text, "blocked") {
		t.Errorf("DROP must come back as the CLI's blocked error: %+v", res)
	}
}
