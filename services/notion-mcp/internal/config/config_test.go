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
  token: SECRET-ONE
  url: https://api.notion.com
profiles:
  work:
    token: SECRET-TWO
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:       func(path string) climcp.ConfigAdapter { return New("", path) },
		NewBin:    func(bin, path string) climcp.ConfigAdapter { return New(bin, path) },
		VerifyCmd: "user me",
		Sample:    sample,
		Secrets:   []string{"SECRET-ONE", "SECRET-TWO"},
		Comment:   "# keep-me",
		Unknown:   "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Secrets["token"] = "SECRET-CHANGED"
		},
		NewProfile: &climcp.ConfigProfile{Name: "ops", Values: map[string]string{}, Secrets: map[string]string{"token": "SECRET-NEW"}},
		Bad:        func(p *climcp.ConfigProfile) { delete(p.Secrets, "token") },
	})
}

func runConfig(t *testing.T, a climcp.ConfigAdapter, stdin string, args ...string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := climcp.RunConfig(context.Background(), a, args, strings.NewReader(stdin), &out)
	return code, out.String()
}

// 비밀 칸은 kind:secret으로 선언돼 하이브 설정 화면이 저장된 키에서 고르게 한다.
func TestSchemaDeclaresTheTokenAsASecret(t *testing.T) {
	code, out := runConfig(t, New("", ""), "", "schema")
	if code != 0 {
		t.Fatalf("code=%d %s", code, out)
	}
	var s climcp.ConfigSchema
	if err := json.Unmarshal([]byte(out), &s); err != nil {
		t.Fatal(err)
	}
	if !s.Profiles {
		t.Error("notion-cli has profiles, schema.profiles = false")
	}
	var token *climcp.ConfigField
	for i := range s.Fields {
		if s.Fields[i].Key == "token" {
			token = &s.Fields[i]
		}
		if s.Fields[i].Key != "token" && s.Fields[i].Kind == "secret" {
			t.Errorf("only the token is a secret, but %q is too", s.Fields[i].Key)
		}
	}
	if token == nil {
		t.Fatalf("no token field in %s", out)
	}
	if token.Kind != "secret" || !token.Required {
		t.Errorf("token = %+v, want kind=secret required=true", *token)
	}
}

// apply 뒤 get은 비밀 값을 내지 않고 secrets_set으로 "있다"만 알린다.
func TestApplyThenGetShowsSecretsSet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.yaml")
	a := New("", path)

	st := climcp.ConfigState{Profiles: []climcp.ConfigProfile{{
		Name:    "default",
		Default: true,
		Values:  map[string]string{"timeout": "45"},
		Secrets: map[string]string{"token": "SECRET-APPLIED"},
	}}}
	in, _ := json.Marshal(st)
	if code, out := runConfig(t, a, string(in), "apply"); code != 0 {
		t.Fatalf("apply: code=%d %s", code, out)
	}

	code, out := runConfig(t, a, "", "get")
	if code != 0 {
		t.Fatalf("get: code=%d %s", code, out)
	}
	if strings.Contains(out, "SECRET-APPLIED") {
		t.Fatalf("get leaked the token: %s", out)
	}
	var got climcp.ConfigState
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Profiles) != 1 {
		t.Fatalf("profiles = %+v, want one", got.Profiles)
	}
	p := got.Profiles[0]
	if len(p.SecretsSet) != 1 || p.SecretsSet[0] != "token" {
		t.Errorf("secrets_set = %v, want [token]", p.SecretsSet)
	}
	if p.Values["timeout"] != "45" {
		t.Errorf("timeout = %q, want 45", p.Values["timeout"])
	}

	file, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(file), "timeout: 45") {
		t.Errorf("timeout must be written as a number:\n%s", file)
	}
}

// 진짜 notion-cli처럼 오류 봉투를 표준 오류로 내는 CLI에서도 verify는 ok:false와 안내를 낸다.
func TestVerifyWithoutATokenIsNotOKAndSaysWhy(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "notion-cli")
	script := `#!/bin/sh
echo '{"status":"error","error":{"code":"auth","message":"프로필 \"default\"에 토큰이 없습니다 — notion-cli auth login 또는 NOTION_CLI_TOKEN으로 지정하세요"}}' >&2
exit 2
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("default: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	code, out := runConfig(t, New(bin, path), "", "verify")
	if code != 0 {
		t.Fatalf("a failed connection is still exit 0, got code=%d %s", code, out)
	}
	var res climcp.ConfigVerifyResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.OK {
		t.Error("ok = true, want false")
	}
	if !strings.Contains(res.Message, "토큰이 없습니다") {
		t.Errorf("message = %q, want the CLI's guidance", res.Message)
	}
}

// 릴리스 금지 문자열 검사(scripts/release/check-strings.sh)에 스키마 도움말이 걸리지 않아야 한다.
func TestSchemaHasNoTokenPattern(t *testing.T) {
	b, err := json.Marshal(New("", "").Schema())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"xox", "ghp_", "glpat-", "github_pat_", "AKIA", "secret_", "ntn_"} {
		if strings.Contains(string(b), p) {
			t.Errorf("schema contains the token-like text %q: %s", p, b)
		}
	}
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""), climcp.KeyAuth("token"))
}
