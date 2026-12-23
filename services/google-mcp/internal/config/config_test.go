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
	"gopkg.in/yaml.v3"
)

const sample = `# keep-me
default:
  client_id: app-1.apps.googleusercontent.com
  client_secret: s3cret-value
  refresh_token: rt-old-value
  timeout: 30
  scopes:
    gmail: readonly
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:     func(path string) climcp.ConfigAdapter { return New("", path) },
		Sample:  sample,
		Secrets: []string{"s3cret-value", "rt-old-value"},
		Comment: "# keep-me",
		Unknown: "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Values["scope_drive"] = "file"
		},
		NewProfile: &climcp.ConfigProfile{
			Name:    "work",
			Values:  map[string]string{"client_id": "app-w"},
			Secrets: map[string]string{"client_secret": "cs-w", "refresh_token": "rt-w"},
		},
		// An own client needs both halves.
		Bad: func(p *climcp.ConfigProfile) { delete(p.Secrets, "client_secret") },
	})
}

// run drives the adapter like the `config` command and returns the exit code
// and standard output.
func run(t *testing.T, a climcp.ConfigAdapter, stdin string, args ...string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := climcp.RunConfig(context.Background(), a, args, strings.NewReader(stdin), &out)
	return code, out.String()
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// fakeCLI answers like google-cli: `auth status --verify` succeeds. Every call
// is appended to the .calls file next to the script.
func fakeCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "google-cli")
	script := `#!/bin/sh
echo "$@" >> "$0.calls"
echo '{"status":"success","data":{"loggedIn":true}}'
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func calls(bin string) string {
	b, _ := os.ReadFile(bin + ".calls")
	return string(b)
}

func TestSchemaDeclaresSecretFieldsAndScopeChoices(t *testing.T) {
	code, out := run(t, New("", ""), "", "schema")
	var s climcp.ConfigSchema
	if code != 0 || json.Unmarshal([]byte(out), &s) != nil {
		t.Fatalf("code=%d %s", code, out)
	}
	fields := map[string]climcp.ConfigField{}
	for _, f := range s.Fields {
		fields[f.Key] = f
	}
	want := map[string]string{
		"client_id": "text", "client_secret": "secret", "refresh_token": "secret",
		"scope_gmail": "choice", "scope_calendar": "choice", "scope_drive": "choice", "scope_chat": "choice", "scope_keep": "choice",
	}
	for k, v := range want {
		if fields[k].Kind != v {
			t.Errorf("field %s kind = %q, want %q", k, fields[k].Kind, v)
		}
	}
	if got := strings.Join(fields["scope_gmail"].Choices, ","); got != "readonly,compose,modify,write" {
		t.Errorf("gmail choices = %s", got)
	}
	if ads := fields["scope_ads"]; ads.Kind != "choice" || strings.Join(ads.Choices, ",") != "readonly" || !strings.Contains(ads.Help, "하이브는 조회만 한다") {
		t.Errorf("ads scope = %+v", ads)
	}
	if !s.Profiles {
		t.Error("each account is a profile: profiles must be true")
	}
}

func TestApplyThenGetShowsSecretsSetAndWritesScopes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	a := New("", path)
	in := `{"profiles":[{"name":"default","default":true,"values":{"client_id":"app-2","scope_gmail":"compose","scope_drive":"file"},"secrets":{"client_secret":"cs","refresh_token":"rt1"}}]}`
	if code, out := run(t, a, in, "apply"); code != 0 {
		t.Fatalf("apply code=%d %s", code, out)
	}
	raw, _ := os.ReadFile(path)
	var doc struct {
		Default struct {
			ClientID     string            `yaml:"client_id"`
			ClientSecret string            `yaml:"client_secret"`
			RefreshToken string            `yaml:"refresh_token"`
			Scopes       map[string]string `yaml:"scopes"`
		} `yaml:"default"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	d := doc.Default
	if d.ClientID != "app-2" || d.ClientSecret != "cs" || d.RefreshToken != "rt1" || d.Scopes["gmail"] != "compose" || d.Scopes["drive"] != "file" || len(d.Scopes) != 2 {
		t.Errorf("file = %s", raw)
	}

	code, out := run(t, a, "", "get")
	if code != 0 || strings.Contains(out, "rt1") || strings.Contains(out, `"cs"`) {
		t.Fatalf("get must not print secrets: code=%d %s", code, out)
	}
	var st climcp.ConfigState
	if err := json.Unmarshal([]byte(out), &st); err != nil || len(st.Profiles) != 1 {
		t.Fatalf("get = %s", out)
	}
	set := strings.Join(st.Profiles[0].SecretsSet, ",")
	for _, k := range []string{"client_secret", "refresh_token"} {
		if !strings.Contains(set, k) {
			t.Errorf("secrets_set = %v, want %s", st.Profiles[0].SecretsSet, k)
		}
	}
	if st.Profiles[0].Values["scope_gmail"] != "compose" {
		t.Errorf("values = %v", st.Profiles[0].Values)
	}
}

func TestApplyClearsAScopeAndRenderNeedsNoFile(t *testing.T) {
	path := writeConfig(t, sample)
	a := New("", path)
	in := `{"profiles":[{"name":"default","default":true,"values":{"client_id":"app-1.apps.googleusercontent.com","scope_gmail":""},"secrets":{"client_secret":"s3cret-value","refresh_token":"rt-old-value"}}]}`
	if code, out := run(t, a, in, "apply"); code != 0 {
		t.Fatalf("apply code=%d %s", code, out)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "gmail:") {
		t.Errorf("cleared scope still in file:\n%s", raw)
	}

	// The runtime path (HIVE_CLI_CONFIG) renders without touching a file.
	text, err := New("", filepath.Join(t.TempDir(), "never-written.yaml")).Render(climcp.ConfigState{Profiles: []climcp.ConfigProfile{{
		Name: "default", Default: true,
		Values:  map[string]string{"client_id": "c", "scope_chat": "readonly"},
		Secrets: map[string]string{"client_secret": "s", "refresh_token": "r"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"client_id: c", "chat: readonly", "refresh_token: r"} {
		if !strings.Contains(string(text), want) {
			t.Errorf("rendered config lacks %q:\n%s", want, text)
		}
	}
}

func TestApplyRejectsAnUnknownScopeLevel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	in := `{"profiles":[{"name":"default","default":true,"values":{"client_id":"c","scope_keep":"compose"},"secrets":{"client_secret":"s","refresh_token":"r"}}]}`
	if code, _ := run(t, New("", path), in, "apply"); code == 0 {
		t.Error("keep has no compose level; apply must refuse it")
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("a refused apply must not write the file")
	}
}

func TestVerifyWithoutKeysIsNotOKAndExplains(t *testing.T) {
	path := writeConfig(t, "default:\n  client_id: app-1\n")
	bin := fakeCLI(t)
	code, out := run(t, New(bin, path), "", "verify")
	var res climcp.ConfigVerifyResult
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.OK {
		t.Fatalf("code=%d %s", code, out)
	}
	for _, want := range []string{"client_secret", "refresh_token", "auth login"} {
		if !strings.Contains(res.Message, want) {
			t.Errorf("message lacks %q: %s", want, res.Message)
		}
	}
	if calls(bin) != "" {
		t.Errorf("the CLI must not be called without keys: %q", calls(bin))
	}
}

func TestVerifyRunsAuthStatusWhenKeysAreSet(t *testing.T) {
	path := writeConfig(t, sample)
	bin := fakeCLI(t)
	code, out := run(t, New(bin, path), "", "verify")
	var res climcp.ConfigVerifyResult
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || !res.OK {
		t.Fatalf("code=%d %s", code, out)
	}
	if got := calls(bin); !strings.Contains(got, "auth status --verify") {
		t.Errorf("calls = %q", got)
	}
	if strings.Contains(out, "rt-old-value") || strings.Contains(out, "s3cret-value") {
		t.Errorf("verify must not print secrets: %s", out)
	}
}

func TestSchemaAuth(t *testing.T) {
	for ready, bin := range map[bool]string{false: "", true: loginCLI(t, true)} {
		configtest.Auth(t, New(bin, ""),
			climcp.ConfigAuth{Method: climcp.AuthLogin, Label: "구글 로그인", Fields: []string{}, Fills: []string{"refresh_token"}, Ready: ready},
			climcp.ConfigAuth{Method: climcp.AuthLogin, ID: "own", Label: "내 클라이언트로 로그인", Fields: []string{"client_id", "client_secret"}, Fills: []string{"refresh_token"}, Ready: true},
			climcp.ConfigAuth{Method: climcp.AuthKey, Label: "직접 만든 키", Fields: []string{"client_id", "client_secret", "refresh_token"}, Ready: true},
		)
	}
}
