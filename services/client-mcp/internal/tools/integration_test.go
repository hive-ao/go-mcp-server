package tools

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

// TestIntegration runs http_request against a real client-cli binary given by
// CLIENT_MCP_CLI_BIN; it is skipped when the variable is unset.
func TestIntegration(t *testing.T) {
	bin := os.Getenv("CLIENT_MCP_CLI_BIN")
	if bin == "" {
		t.Skip("CLIENT_MCP_CLI_BIN이 없어 실제 client-cli 통합 테스트를 건너뜁니다")
	}
	if _, err := os.Stat(bin); err != nil {
		t.Skipf("client-cli를 찾을 수 없습니다: %v", err)
	}
	// 허용 목록이 없는 상태 — DELETE는 막혀야 한다.
	skipIfAllowFileExists(t)

	var deletes atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			deletes.Add(1)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Set-Cookie", "session=s3cret")
		_, _ = w.Write([]byte(`{"ok":true,"path":"` + r.URL.Path + `"}`))
	}))
	defer srv.Close()
	s := connect(t, bin)

	res := call(t, s, "http_request", map[string]any{"method": "GET", "url": srv.URL + "/items", "headers": []string{"Authorization: Bearer t0ken"}})
	got := text(res)
	if res.IsError || !strings.Contains(got, `"status":200`) || !strings.Contains(got, `{\"ok\":true,\"path\":\"/items\"}`) {
		t.Fatalf("GET: %s", got)
	}
	if strings.Contains(got, "t0ken") || strings.Contains(got, "s3cret") {
		t.Errorf("secret header values must be redacted: %s", got)
	}

	res = call(t, s, "http_request", map[string]any{"method": "DELETE", "url": srv.URL + "/items/1"})
	if !res.IsError || !strings.Contains(text(res), "not_allowed") {
		t.Errorf("DELETE must be blocked: %s", text(res))
	}
	t.Logf("DELETE 거부: %s", text(res))
	if n := deletes.Load(); n != 0 {
		t.Errorf("blocked DELETE must send nothing, server got %d", n)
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
