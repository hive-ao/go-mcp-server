// @author Seok Kyun. Choi.
// @since 2026-12-10
package config

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// TestRealCLIVerify runs `config verify` against a real brave-cli and a local
// fake of the Brave Search API. It is skipped unless BRAVE_MCP_CLI_BIN points
// at a brave-cli.
func TestRealCLIVerify(t *testing.T) {
	bin := os.Getenv("BRAVE_MCP_CLI_BIN")
	if bin == "" {
		t.Skip("BRAVE_MCP_CLI_BIN가 없어 건너뜀")
	}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Subscription-Token") != "good-token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"code":"SUBSCRIPTION_TOKEN_INVALID","status":401}}`))
			return
		}
		_, _ = w.Write([]byte(`{"type":"search","query":{"original":"brave"},"web":{"results":[]}}`))
	}))
	defer api.Close()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("BRAVE_CLI_BASE_URL", api.URL)
	t.Setenv("BRAVE_CLI_TOKEN", "")

	verify := func(t *testing.T, path string) climcp.ConfigVerifyResult {
		t.Helper()
		code, out := run(t, New(bin, path), "", "verify")
		var res climcp.ConfigVerifyResult
		if code != 0 || json.Unmarshal([]byte(out), &res) != nil {
			t.Fatalf("code=%d %s", code, out)
		}
		return res
	}

	t.Run("no token", func(t *testing.T) {
		res := verify(t, filepath.Join(t.TempDir(), "config.yaml"))
		if res.OK || !strings.Contains(res.Message, "토큰") {
			t.Errorf("토큰이 없으면 ok:false와 안내여야 한다: %+v", res)
		}
	})

	t.Run("applied token works, a wrong one does not", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.yaml")
		for token, wantOK := range map[string]bool{"good-token": true, "bad-token": false} {
			in := `{"profiles":[{"name":"default","default":true,"values":{},"secrets":{"token":"` + token + `"}}]}`
			if code, out := run(t, New(bin, path), in, "apply"); code != 0 {
				t.Fatalf("apply: %d %s", code, out)
			}
			if res := verify(t, path); res.OK != wantOK {
				t.Errorf("token %s: %+v, want ok=%v", token, res, wantOK)
			}
		}
	})
}
