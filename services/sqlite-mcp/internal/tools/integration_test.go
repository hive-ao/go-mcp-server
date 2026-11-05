package tools

import (
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestIntegration runs the tools against a real sqlite-cli binary given by
// SQLITE_MCP_CLI_BIN; it is skipped when the variable is unset.
func TestIntegration(t *testing.T) {
	bin := os.Getenv("SQLITE_MCP_CLI_BIN")
	if bin == "" {
		t.Skip("SQLITE_MCP_CLI_BIN이 없어 실제 sqlite-cli 통합 테스트를 건너뜁니다")
	}
	if _, err := os.Stat(bin); err != nil {
		t.Skipf("sqlite-cli를 찾을 수 없습니다: %v", err)
	}
	// 허용 목록이 없는 상태 — DELETE는 막혀야 한다.
	skipIfAllowFileExists(t)
	s := connect(t, bin)
	db := filepath.Join(t.TempDir(), "app.db")

	res := call(t, s, "query", map[string]any{"db": db, "sql": "SELECT 1"})
	if !res.IsError || !strings.Contains(text(res), "not_found") {
		t.Fatalf("missing DB must be not_found without create: %s", text(res))
	}
	if _, err := os.Stat(db); !os.IsNotExist(err) {
		t.Fatal("DB file must not be created without create")
	}

	steps := []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"db": db, "create": true, "sql": "CREATE TABLE notes (id INTEGER PRIMARY KEY, body TEXT)"}, `"rows_affected"`},
		{map[string]any{"db": db, "sql": "INSERT INTO notes (body) VALUES ('a'), ('b')"}, `"rows_affected":2`},
		{map[string]any{"db": db, "sql": "SELECT id, body FROM notes ORDER BY id"}, `"rows":[[1,"a"],[2,"b"]]`},
	}
	for _, st := range steps {
		res := call(t, s, "query", st.args)
		if res.IsError || !strings.Contains(text(res), st.want) {
			t.Fatalf("query %v: got %s, want %s", st.args["sql"], text(res), st.want)
		}
	}

	if res := call(t, s, "tables", map[string]any{"db": db}); res.IsError || !strings.Contains(text(res), `"name":"notes"`) {
		t.Errorf("tables: %s", text(res))
	}
	if res := call(t, s, "schema", map[string]any{"db": db, "table": "notes"}); res.IsError || !strings.Contains(text(res), "CREATE TABLE notes") {
		t.Errorf("schema: %s", text(res))
	}

	res = call(t, s, "query", map[string]any{"db": db, "sql": "DELETE FROM notes"})
	if !res.IsError || !strings.Contains(text(res), "blocked") {
		t.Errorf("DELETE must be blocked: %s", text(res))
	}
	t.Logf("DELETE 거부: %s", text(res))
	res = call(t, s, "query", map[string]any{"db": db, "sql": "SELECT count(*) FROM notes"})
	if !strings.Contains(text(res), `"rows":[[2]]`) {
		t.Errorf("rows must remain after blocked DELETE: %s", text(res))
	}
}

// skipIfAllowFileExists skips when the person running the tests has a real
// allow list: the CLI's allow file can't be moved by an environment variable
// (go-platform-cli pkg/guard), so these "closed by default" checks would
// depend on it.
func skipIfAllowFileExists(t *testing.T) {
	t.Helper()
	u, err := user.LookupId(strconv.Itoa(os.Getuid()))
	if err != nil {
		return
	}
	p := filepath.Join(u.HomeDir, ".config", "hive-cli", "allow.yaml")
	if _, err := os.Stat(p); err == nil {
		t.Skipf("%s가 있어 기본으로 막힘을 시험할 수 없어 건너뜁니다", p)
	}
}
