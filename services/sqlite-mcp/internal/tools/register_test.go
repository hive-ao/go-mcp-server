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
	server := mcp.NewServer(&mcp.Implementation{Name: "sqlite-mcp-test", Version: "test"}, nil)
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
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// fakeCLI echoes its argv; a query whose --sql starts with DELETE comes back
// as sqlite-cli's blocked error.
func fakeCLI(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "sqlite-cli")
	script := `#!/bin/sh
case "$5" in
  DELETE*) echo '{"status":"error","error":{"code":"blocked","message":"sqlite: query DELETE는 기본으로 막혀 있습니다"}}'; exit 2 ;;
  *) printf '{"status":"success","data":{"argv":"%s"}}\n' "$*" ;;
esac
`
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func call(t *testing.T, s *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return res
}

func text(res *mcp.CallToolResult) string { return res.Content[0].(*mcp.TextContent).Text }

func TestToolList(t *testing.T) {
	list, err := connect(t, fakeCLI(t)).ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
	}
	if strings.Join(names, ",") != "query,schema,tables" {
		t.Errorf("tools = %v", names)
	}
}

func TestArgv(t *testing.T) {
	s := connect(t, fakeCLI(t))
	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{"query", map[string]any{"db": "a.db", "sql": "SELECT 1"}, `query --db a.db --sql SELECT 1 --agent --json"`},
		{"query", map[string]any{"db": "a.db", "sql": "CREATE TABLE t (id)", "create": true, "timeout": "5s"}, `query --db a.db --sql CREATE TABLE t (id) --create --timeout 5s --agent --json"`},
		{"tables", map[string]any{"db": "a.db"}, `tables --db a.db --agent --json"`},
		{"tables", map[string]any{"db": "a.db", "timeout": "3s"}, `tables --db a.db --timeout 3s --agent --json"`},
		{"schema", map[string]any{"db": "a.db"}, `schema --db a.db --agent --json"`},
		{"schema", map[string]any{"db": "a.db", "table": "notes", "timeout": "3s"}, `schema --db a.db --table notes --timeout 3s --agent --json"`},
	}
	for _, c := range cases {
		res := call(t, s, c.name, c.args)
		if res.IsError || !strings.Contains(text(res), `"argv":"`+c.want) {
			t.Errorf("%s %v: got %s", c.name, c.args, text(res))
		}
	}
}

func TestDeleteBlockedByCLI(t *testing.T) {
	res := call(t, connect(t, fakeCLI(t)), "query", map[string]any{"db": "a.db", "sql": "DELETE FROM t"})
	if !res.IsError || !strings.Contains(text(res), "blocked") || !strings.Contains(text(res), "query DELETE") {
		t.Errorf("DELETE must come back as the CLI's blocked error: %s", text(res))
	}
}
