// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

// TestRealCLIWithFakeAPI runs the tools through a real brave-cli against a
// local fake of the Brave Search API (BRAVE_CLI_BASE_URL). It is skipped
// unless BRAVE_MCP_CLI_BIN points at a brave-cli.
func TestRealCLIWithFakeAPI(t *testing.T) {
	bin := os.Getenv("BRAVE_MCP_CLI_BIN")
	if bin == "" {
		t.Skip("BRAVE_MCP_CLI_BIN가 없어 건너뜀")
	}

	var mu sync.Mutex
	var queries []string
	var tokens []string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		queries = append(queries, r.URL.Query().Get("q"))
		tokens = append(tokens, r.Header.Get("X-Subscription-Token"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("q") == "quota-please" {
			w.Header().Set("X-RateLimit-Remaining", "0, 0")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"type":"ErrorResponse","error":{"code":"RATE_LIMITED","status":429}}`))
			return
		}
		w.Header().Set("X-RateLimit-Limit", "1, 2000")
		w.Header().Set("X-RateLimit-Remaining", "0, 1999")
		_, _ = w.Write([]byte(`{"type":"search","query":{"original":"` + r.URL.Query().Get("q") + `"},"web":{"results":[{"title":"Brave","url":"https://brave.com","description":"Search"}]}}`))
	}))
	defer api.Close()

	home := t.TempDir() // no ~/.config/hive-cli/allow.yaml: nothing guarded is open
	t.Setenv("HOME", home)
	t.Setenv("BRAVE_CLI_BASE_URL", api.URL)
	t.Setenv("BRAVE_CLI_TOKEN", "test-token-1234")
	session := connect(t, bin)
	h := &harness{session: session}

	t.Run("web_search returns the API's results", func(t *testing.T) {
		text, isErr := h.call(t, "web_search", map[string]any{"query": "brave search", "count": 1})
		if isErr || !strings.Contains(text, "https://brave.com") || !strings.Contains(text, "rate_limit") {
			t.Fatalf("isErr=%v %s", isErr, text)
		}
	})

	t.Run("a query that starts with a dash reaches the API intact", func(t *testing.T) {
		text, isErr := h.call(t, "web_search", map[string]any{"query": "-exclude me --help"})
		if isErr {
			t.Fatalf("툴 오류: %s", text)
		}
		mu.Lock()
		got := queries[len(queries)-1]
		mu.Unlock()
		if got != "-exclude me --help" {
			t.Errorf("API가 받은 q = %q", got)
		}
	})

	t.Run("the token reaches the API as the subscription header", func(t *testing.T) {
		mu.Lock()
		got := tokens[len(tokens)-1]
		mu.Unlock()
		if got != "test-token-1234" {
			t.Errorf("X-Subscription-Token = %q", got)
		}
	})

	t.Run("429 becomes a clear quota error", func(t *testing.T) {
		text, isErr := h.call(t, "web_search", map[string]any{"query": "quota-please"})
		if !isErr || !strings.HasPrefix(text, "quota: ") || !strings.Contains(text, "요금제") {
			t.Fatalf("isErr=%v %q", isErr, text)
		}
	})

	t.Run("api GET passes through, POST is closed by default", func(t *testing.T) {
		text, isErr := h.call(t, "api", map[string]any{"path": "web/search", "fields": map[string]any{"q": "via-api"}})
		if isErr || !strings.Contains(text, "via-api") {
			t.Fatalf("GET: isErr=%v %s", isErr, text)
		}
		text, isErr = h.call(t, "api", map[string]any{"path": "web/search", "method": "POST", "body": `{"q":"x"}`})
		if !isErr || !strings.HasPrefix(text, "not_allowed: ") {
			t.Fatalf("POST: isErr=%v %q", isErr, text)
		}
		text, isErr = h.call(t, "api", map[string]any{"path": "web/search", "method": "DELETE"})
		if !isErr {
			t.Fatalf("DELETE가 열렸다: %s", text)
		}
	})

	t.Run("auth_status never prints the whole token", func(t *testing.T) {
		text, isErr := h.call(t, "auth_status", map[string]any{})
		if isErr || strings.Contains(text, "test-token-1234") || !strings.Contains(text, "1234") {
			t.Fatalf("isErr=%v %s", isErr, text)
		}
	})
}
