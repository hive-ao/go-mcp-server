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

// sample mirrors brave-cli's config file: the keys sit at the root of the file.
const sample = `# keep-me
token: SECRET-TOKEN-1
timeout: 30
country: KR
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:       func(path string) climcp.ConfigAdapter { return New("", path) },
		NewBin:    func(bin, path string) climcp.ConfigAdapter { return New(bin, path) },
		VerifyCmd: "web brave --count 1",
		Flat:      true,
		Sample:    sample,
		Secrets:   []string{"SECRET-TOKEN-1"},
		Comment:   "# keep-me",
		Unknown:   "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Secrets["token"] = "SECRET-TOKEN-CHANGED"
		},
	})
}

func run(t *testing.T, a climcp.ConfigAdapter, stdin string, args ...string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := climcp.RunConfig(context.Background(), a, args, strings.NewReader(stdin), &out)
	return code, out.String()
}

func TestSchemaDeclaresTokenAsSecret(t *testing.T) {
	code, out := run(t, New("", ""), "", "schema")
	var s climcp.ConfigSchema
	if code != 0 || json.Unmarshal([]byte(out), &s) != nil {
		t.Fatalf("code=%d %s", code, out)
	}
	if s.Profiles {
		t.Error("brave-cli에는 프로필이 없다")
	}
	secrets := map[string]bool{}
	for _, f := range s.Fields {
		if f.Kind == "secret" {
			secrets[f.Key] = f.Required
		}
	}
	if req, ok := secrets["token"]; !ok || !req {
		t.Fatalf("token은 필수 secret 칸이어야 한다: %+v", s.Fields)
	}
	if len(secrets) != 1 {
		t.Errorf("secret 칸은 token 하나뿐이어야 한다: %v", secrets)
	}
}

func TestApplyThenGetShowsSecretsSetWithoutValue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	a := New("", path)
	in := `{"profiles":[{"name":"default","default":true,"values":{"country":"KR","safesearch":"strict","timeout":"20"},"secrets":{"token":"SECRET-TOKEN-NEW"}}]}`
	if code, out := run(t, a, in, "apply"); code != 0 {
		t.Fatalf("apply: code=%d %s", code, out)
	}

	code, out := run(t, a, "", "get")
	if code != 0 {
		t.Fatalf("get: code=%d %s", code, out)
	}
	if strings.Contains(out, "SECRET-TOKEN-NEW") {
		t.Fatalf("get 출력에 토큰 값이 있다: %s", out)
	}
	var st climcp.ConfigState
	if err := json.Unmarshal([]byte(out), &st); err != nil || len(st.Profiles) != 1 {
		t.Fatalf("get 출력: %v %s", err, out)
	}
	p := st.Profiles[0]
	if len(p.SecretsSet) != 1 || p.SecretsSet[0] != "token" {
		t.Errorf("secrets_set = %v, want [token]", p.SecretsSet)
	}
	if p.Values["country"] != "KR" || p.Values["safesearch"] != "strict" || p.Values["timeout"] != "20" {
		t.Errorf("values = %v", p.Values)
	}

	raw, _ := os.ReadFile(path)
	text := string(raw)
	for _, want := range []string{"token: SECRET-TOKEN-NEW", "country: KR", "timeout: 20"} {
		if !strings.Contains(text, want) {
			t.Errorf("파일 최상위에 %q가 없다:\n%s", want, text)
		}
	}
	if strings.Contains(text, "default:") {
		t.Errorf("brave-cli는 default 섹션을 읽지 않는다 — 키는 최상위여야 한다:\n%s", text)
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("파일 권한 = %v (err %v), want 600", fi, err)
	}
}

func TestApplyWithoutTokenIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	in := `{"profiles":[{"name":"default","default":true,"values":{"country":"KR"},"secrets":{}}]}`
	if code, out := run(t, New("", path), in, "apply"); code == 0 {
		t.Fatalf("토큰 없는 새 설정이 받아들여졌다: %s", out)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("오류인데 파일이 만들어졌다")
	}
}

func TestSafesearchOnlyAcceptsKnownValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	in := `{"profiles":[{"name":"default","default":true,"values":{"safesearch":"loose"},"secrets":{"token":"SECRET-TOKEN-NEW"}}]}`
	if code, out := run(t, New("", path), in, "apply"); code == 0 {
		t.Fatalf("알 수 없는 safesearch가 받아들여졌다: %s", out)
	}
}

// failingCLI stands in for brave-cli without a token: it answers with the
// agent error on standard error and exit code 2, like the real CLI.
func failingCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "brave-cli")
	script := "#!/bin/sh\n" +
		`echo '{"status":"error","error":{"code":"auth","message":"Brave Search API 토큰이 없습니다 — brave-cli auth login 또는 BRAVE_CLI_TOKEN"}}' >&2` + "\n" +
		"exit 2\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestVerifyWithoutTokenIsOkFalseWithGuidance(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	code, out := run(t, New(failingCLI(t), path), "", "verify")
	var res climcp.ConfigVerifyResult
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil {
		t.Fatalf("code=%d %s", code, out)
	}
	if res.OK {
		t.Fatal("토큰이 없는데 ok:true")
	}
	if !strings.Contains(res.Message, "토큰") {
		t.Errorf("안내가 없다: %q", res.Message)
	}
}

func TestRuntimeConfigRendersTokenAtRoot(t *testing.T) {
	st := climcp.ConfigState{Profiles: []climcp.ConfigProfile{{
		Name: "default", Default: true,
		Values:  map[string]string{"country": "US"},
		Secrets: map[string]string{"token": "SECRET-TOKEN-ENV"},
	}}}
	out, err := New("", "").Render(st)
	if err != nil {
		t.Fatal(err)
	}
	text := string(out)
	if !strings.Contains(text, "token: SECRET-TOKEN-ENV") || !strings.Contains(text, "country: US") || strings.Contains(text, "default:") {
		t.Errorf("BRAVE_CLI_CONFIG_DATA 내용이 brave-cli 모양이 아니다:\n%s", text)
	}
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""), climcp.KeyAuth("token"))
}
