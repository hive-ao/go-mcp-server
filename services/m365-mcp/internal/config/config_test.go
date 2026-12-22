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
  client_id: app-1
  client_secret: s3cret-value
  tenant: common
  timeout: 30
auth:
  refresh_token: rt-old-value
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:     func(path string) climcp.ConfigAdapter { return New("", path) },
		Flat:    true,
		Sample:  sample,
		Secrets: []string{"s3cret-value", "rt-old-value"},
		Comment: "# keep-me",
		Unknown: "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Values["tenant"] = "organizations"
		},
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

// fakeCLI answers like m365-cli: mail folders succeeds, auth status reports
// the given rotated flag, auth export returns the rotated token. Every call is
// appended to the .calls file next to the script.
func fakeCLI(t *testing.T, rotated bool) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "m365-cli")
	flag := "false"
	if rotated {
		flag = "true"
	}
	script := `#!/bin/sh
echo "$@" >> "$0.calls"
case "$*" in
  *"auth status"*) echo '{"status":"success","data":{"loggedIn":true,"refreshTokenRotated":` + flag + `}}' ;;
  *"auth export"*) echo '{"status":"success","data":{"refresh_token":"rt-rotated-value","fingerprint":"abc"}}' ;;
  *) echo '{"status":"success","data":{}}' ;;
esac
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

func TestSchemaDeclaresSecretFields(t *testing.T) {
	code, out := run(t, New("", ""), "", "schema")
	var s climcp.ConfigSchema
	if code != 0 || json.Unmarshal([]byte(out), &s) != nil {
		t.Fatalf("code=%d %s", code, out)
	}
	kinds := map[string]string{}
	for _, f := range s.Fields {
		kinds[f.Key] = f.Kind
	}
	want := map[string]string{"client_id": "text", "client_secret": "secret", "tenant": "text", "refresh_token": "secret"}
	for k, v := range want {
		if kinds[k] != v {
			t.Errorf("field %s kind = %q, want %q (%v)", k, kinds[k], v, kinds)
		}
	}
	if s.Profiles {
		t.Error("m365-cli profiles are token files, not config profiles: profiles must be false")
	}
}

func TestApplyThenGetShowsSecretsSetAndWritesAuthSection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	a := New("", path)
	in := `{"profiles":[{"name":"default","default":true,"values":{"client_id":"app-2","tenant":""},"secrets":{"client_secret":"cs","refresh_token":"rt1"}}]}`
	if code, out := run(t, a, in, "apply"); code != 0 {
		t.Fatalf("apply code=%d %s", code, out)
	}
	raw, _ := os.ReadFile(path)
	var doc struct {
		Default struct {
			ClientID     string `yaml:"client_id"`
			ClientSecret string `yaml:"client_secret"`
			Tenant       string `yaml:"tenant"`
		} `yaml:"default"`
		Auth struct {
			RefreshToken string `yaml:"refresh_token"`
		} `yaml:"auth"`
	}
	if err := yamlUnmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Default.ClientID != "app-2" || doc.Default.ClientSecret != "cs" || doc.Auth.RefreshToken != "rt1" || doc.Default.Tenant != "" {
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
	if !strings.Contains(set, "client_secret") || !strings.Contains(set, "refresh_token") {
		t.Errorf("secrets_set = %v", st.Profiles[0].SecretsSet)
	}
}

func TestVerifyWithoutRefreshTokenAsksForLogin(t *testing.T) {
	path := writeConfig(t, "default:\n  client_id: app-1\n")
	bin := fakeCLI(t, false)
	code, out := run(t, New(bin, path), "", "verify")
	var res climcp.ConfigVerifyResult
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.OK || !strings.Contains(res.Message, "auth login") {
		t.Fatalf("code=%d %s", code, out)
	}
	if calls(bin) != "" {
		t.Errorf("the CLI must not be called without a token: %q", calls(bin))
	}
}

func TestVerifyReportsRotatedToken(t *testing.T) {
	path := writeConfig(t, sample)
	bin := fakeCLI(t, true)
	code, out := run(t, New(bin, path), "", "verify")
	var res climcp.ConfigVerifyResult
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || !res.OK {
		t.Fatalf("code=%d %s", code, out)
	}
	if !res.SecretsChanged || !strings.HasPrefix(out, `{"secrets_changed":true`) {
		t.Errorf("secrets_changed must be true and first in the JSON: %s", out)
	}
	if res.Detail[RotatedDetailKey] != true || !strings.Contains(res.Message, "config export") {
		t.Errorf("rotation not reported: %+v", res)
	}
	got := calls(bin)
	if !strings.Contains(got, "mail folders --limit 1") || !strings.Contains(got, "auth status") {
		t.Errorf("calls = %q", got)
	}
	if strings.Contains(out, "rt-rotated-value") || strings.Contains(out, "rt-old-value") {
		t.Errorf("verify must not print tokens: %s", out)
	}
}

func TestVerifyNotRotated(t *testing.T) {
	path := writeConfig(t, sample)
	code, out := run(t, New(fakeCLI(t, false), path), "", "verify")
	var res climcp.ConfigVerifyResult
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || !res.OK || res.Detail[RotatedDetailKey] != nil {
		t.Fatalf("code=%d %s", code, out)
	}
	if res.SecretsChanged || strings.Contains(out, "secrets_changed") {
		t.Errorf("secrets_changed must be absent: %s", out)
	}
}

func TestExportReturnsRotatedToken(t *testing.T) {
	path := writeConfig(t, sample)
	bin := fakeCLI(t, true)
	code, out := run(t, New(bin, path), "", "export")
	var st climcp.ConfigState
	if code != 0 || json.Unmarshal([]byte(out), &st) != nil || len(st.Profiles) != 1 {
		t.Fatalf("code=%d %s", code, out)
	}
	if got := st.Profiles[0].Secrets["refresh_token"]; got != "rt-rotated-value" {
		t.Errorf("refresh_token = %q, want the rotated value", got)
	}
	if got := st.Profiles[0].Secrets["client_secret"]; got != "s3cret-value" {
		t.Errorf("client_secret = %q", got)
	}
}

func TestExportKeepsFileTokenWhenNotRotatedAndGetNeverCallsCLI(t *testing.T) {
	path := writeConfig(t, sample)
	bin := fakeCLI(t, false)
	a := New(bin, path)
	code, out := run(t, a, "", "export")
	var st climcp.ConfigState
	if code != 0 || json.Unmarshal([]byte(out), &st) != nil || st.Profiles[0].Secrets["refresh_token"] != "rt-old-value" {
		t.Fatalf("code=%d %s", code, out)
	}
	_ = os.Remove(bin + ".calls")
	if code, out := run(t, a, "", "get"); code != 0 {
		t.Fatalf("get code=%d %s", code, out)
	}
	if calls(bin) != "" {
		t.Errorf("get must not call the CLI: %q", calls(bin))
	}
}

func TestExportWithoutBinaryStillWorks(t *testing.T) {
	path := writeConfig(t, sample)
	code, out := run(t, New("", path), "", "export")
	if code != 0 || !strings.Contains(out, "rt-old-value") {
		t.Fatalf("code=%d %s", code, out)
	}
}

func TestExportTakesCLITokenWhenConfigHasNone(t *testing.T) {
	path := writeConfig(t, "default:\n  client_id: app-1\n")
	code, out := run(t, New(fakeCLI(t, false), path), "", "export")
	var st climcp.ConfigState
	if code != 0 || json.Unmarshal([]byte(out), &st) != nil || st.Profiles[0].Secrets["refresh_token"] != "rt-rotated-value" {
		t.Fatalf("code=%d %s", code, out)
	}
}

func TestExportWithFailingCLIKeepsFileToken(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "m365-cli")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho boom >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, out := run(t, New(bin, writeConfig(t, sample)), "", "export")
	if code != 0 || !strings.Contains(out, "rt-old-value") {
		t.Fatalf("code=%d %s", code, out)
	}
}

func yamlUnmarshal(raw []byte, v any) error { return yaml.Unmarshal(raw, v) }

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""), climcp.ConfigAuth{Method: climcp.AuthKey, Label: "직접 만든 키", Fields: []string{"client_id", "client_secret", "refresh_token"}, Ready: true})
}
