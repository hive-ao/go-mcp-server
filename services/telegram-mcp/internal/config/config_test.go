// @author Seok Kyun. Choi.
// @since 2026-12-10
package config

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp/configtest"
)

const sample = `# keep-me
default:
  bot_token: "123:BOTSECRET1"
  api_id: 12345
  api_hash: APIHASHSECRET1
  session: SESSIONSECRET1
  timeout: 30
profiles:
  work:
    bot_token: "456:BOTSECRET2"
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:     func(path string) climcp.ConfigAdapter { return New("", path) },
		Sample:  sample,
		Secrets: []string{"123:BOTSECRET1", "APIHASHSECRET1", "SESSIONSECRET1", "456:BOTSECRET2"},
		Comment: "# keep-me",
		Unknown: "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Secrets["bot_token"] = "789:CHANGED"
		},
		NewProfile: &climcp.ConfigProfile{Name: "ops", Values: map[string]string{}, Secrets: map[string]string{"bot_token": "789:NEW"}},
	})
}

// The four credentials are secrets: the schema must declare them kind:secret
// so Hive keeps them in its key store.
func TestSchemaSecretsAreSecret(t *testing.T) {
	s := New("", "").Schema()
	want := map[string]bool{"bot_token": true, "api_id": true, "api_hash": true, "session": true}
	for _, f := range s.Fields {
		if !want[f.Key] {
			t.Errorf("unexpected field %q", f.Key)
		}
		if f.Kind != "secret" {
			t.Errorf("field %q kind = %q, want secret", f.Key, f.Kind)
		}
		delete(want, f.Key)
	}
	if len(want) != 0 {
		t.Errorf("missing fields: %v", want)
	}
	if !s.Profiles {
		t.Error("profiles = false, want true")
	}
}

func run(t *testing.T, a climcp.ConfigAdapter, stdin string, args ...string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := climcp.RunConfig(context.Background(), a, args, strings.NewReader(stdin), &out)
	return code, out.String()
}

// apply then get: the new bot token and the session show up as secrets_set,
// api_id is written as a YAML integer, and no value leaks into get.
func TestApplyThenGetShowsSecretsSet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	a := New("", path)
	in := `{"profiles":[{"name":"default","default":true,"values":{},"secrets":{"bot_token":"1:AAA","api_id":"4242","api_hash":"HASH","session":"SESS"}}]}`
	if code, out := run(t, a, in, "apply"); code != 0 {
		t.Fatalf("apply: %d %s", code, out)
	}
	code, out := run(t, a, "", "get")
	if code != 0 {
		t.Fatalf("get: %d %s", code, out)
	}
	for _, secret := range []string{"1:AAA", "HASH", "SESS", "4242"} {
		if strings.Contains(out, secret) {
			t.Errorf("get leaked %q: %s", secret, out)
		}
	}
	var st climcp.ConfigState
	if err := json.Unmarshal([]byte(out), &st); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(st.Profiles[0].SecretsSet, ",")
	for _, k := range []string{"api_hash", "api_id", "bot_token", "session"} {
		if !strings.Contains(got, k) {
			t.Errorf("secrets_set = %q, missing %s", got, k)
		}
	}
	raw, _ := os.ReadFile(path)
	if !strings.Contains(string(raw), "api_id: 4242") {
		t.Errorf("api_id not written as an integer:\n%s", raw)
	}
}

// fakeCLI answers `auth status` with status and `bot me` with botOK.
func fakeCLI(t *testing.T, status string, botOK bool) string {
	t.Helper()
	bot := `echo '{"status":"error","error":{"code":"401","message":"Unauthorized"}}'; exit 1`
	if botOK {
		bot = `echo '{"status":"success","data":{"id":1}}'`
	}
	script := "#!/bin/sh\ncase \"$*\" in\n*\"auth status\"*) echo '{\"status\":\"success\",\"data\":" + status + "}';;\n*\"bot me\"*) " + bot + ";;\nesac\n"
	bin := filepath.Join(t.TempDir(), "telegram-cli")
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func verify(t *testing.T, bin string) climcp.ConfigVerifyResult {
	t.Helper()
	res, err := New(bin, "").Verify(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestVerify(t *testing.T) {
	none := `{"bot_token":false,"api_id":false,"api_hash":false,"session":false,"logged_in":false}`
	bot := `{"bot_token":true,"api_id":false,"api_hash":false,"session":false,"logged_in":false}`
	acct := `{"bot_token":false,"api_id":true,"api_hash":true,"session":true,"logged_in":true}`
	acctOut := `{"bot_token":false,"api_id":true,"api_hash":true,"session":true,"logged_in":false}`
	partial := `{"bot_token":false,"api_id":true,"api_hash":true,"session":false,"logged_in":false}`

	cases := []struct {
		name   string
		status string
		botOK  bool
		ok     bool
		want   string
	}{
		{"no keys", none, true, false, "설정돼 있지 않습니다"},
		{"bot ok", bot, true, true, "봇 연결됨"},
		{"bot rejected", bot, false, false, "Unauthorized"},
		{"account logged in", acct, true, true, "계정 로그인됨"},
		{"session expired", acctOut, true, false, "auth login"},
		{"account without session", partial, true, false, "모두 있어야"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := verify(t, fakeCLI(t, c.status, c.botOK))
			if res.OK != c.ok {
				t.Fatalf("ok = %v, want %v (%s)", res.OK, c.ok, res.Message)
			}
			if !strings.Contains(res.Message, c.want) {
				t.Errorf("message %q lacks %q", res.Message, c.want)
			}
			if !res.OK && !strings.Contains(res.Message, "my.telegram.org") {
				t.Errorf("failure has no guide: %s", res.Message)
			}
		})
	}
}

func TestVerifyMissingBinary(t *testing.T) {
	res := verify(t, "")
	if res.OK || !strings.Contains(res.Message, "찾을 수 없습니다") {
		t.Errorf("res = %+v", res)
	}
}

// verify hands --config and --profile to the CLI like the original commands do.
func TestVerifyPassesConfigAndProfile(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "telegram-cli")
	script := "#!/bin/sh\necho \"$@\" >> \"$0.args\"\necho '{\"status\":\"success\",\"data\":{\"bot_token\":true,\"logged_in\":false}}'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	res, err := New(bin, "/tmp/c.yaml").Verify(context.Background(), "work")
	if err != nil || !res.OK {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	raw, _ := os.ReadFile(bin + ".args")
	want := "--config /tmp/c.yaml --profile work auth status --agent --json\n--config /tmp/c.yaml --profile work bot me --agent --json\n"
	if string(raw) != want {
		t.Errorf("args = %q, want %q", raw, want)
	}
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t,
		New("", ""),
		climcp.ConfigAuth{Method: climcp.AuthKey, Label: "봇 토큰", Fields: []string{"bot_token"}, Ready: true},
		climcp.ConfigAuth{Method: climcp.AuthKey, ID: "account", Label: "계정 API", Fields: []string{"api_id", "api_hash", "session"}, Ready: true})
}
