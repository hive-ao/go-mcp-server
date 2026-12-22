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

func run(t *testing.T, a climcp.ConfigAdapter, stdin string, args ...string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := climcp.RunConfig(context.Background(), a, args, strings.NewReader(stdin), &out)
	return code, out.String()
}

func fakeVerifyCLI(t *testing.T, body string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "apple-cli")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestSchemaHasNoFieldsAndNoSecrets(t *testing.T) {
	code, out := run(t, New(""), "", "schema")
	var s climcp.ConfigSchema
	if code != 0 || json.Unmarshal([]byte(out), &s) != nil {
		t.Fatalf("code=%d %s", code, out)
	}
	if s.Standard != 1 || s.Profiles || len(s.Fields) != 0 {
		t.Errorf("schema = %+v", s)
	}
	if strings.Contains(out, `"kind":"secret"`) {
		t.Errorf("apple-cli has no account key, but schema declares a secret: %s", out)
	}
	if !strings.Contains(out, `"fields":[]`) || !strings.Contains(out, `"lists":[]`) {
		t.Errorf("empty collections must print as []: %s", out)
	}
}

func TestSchemaReportsEnvConfigThroughRuntimeWrapper(t *testing.T) {
	rt, err := climcp.ApplyRuntimeConfig(New(""), "APPLE_CLI_CONFIG_DATA")
	if err != nil {
		t.Fatal(err)
	}
	_, out := run(t, rt.Wrap(New("")), "", "schema")
	if !strings.Contains(out, `"env_config":true`) {
		t.Errorf("env_config missing: %s", out)
	}
}

func TestGetAndExportReturnTheEmptyDefaultProfile(t *testing.T) {
	for _, sub := range []string{"get", "export"} {
		code, out := run(t, New(""), "", sub)
		var st climcp.ConfigState
		if code != 0 || json.Unmarshal([]byte(out), &st) != nil {
			t.Fatalf("%s: code=%d %s", sub, code, out)
		}
		if len(st.Profiles) != 1 || st.Profiles[0].Name != "default" || !st.Profiles[0].Default {
			t.Errorf("%s profiles = %+v", sub, st.Profiles)
		}
		if len(st.Profiles[0].SecretsSet) != 0 || !strings.Contains(out, `"secrets_set":[]`) {
			t.Errorf("%s secrets_set must be an empty array: %s", sub, out)
		}
	}
}

func TestApplyIsANoOpAndRoundTrips(t *testing.T) {
	_, state := run(t, New(""), "", "export")
	code, out := run(t, New(""), state, "apply")
	var res climcp.ConfigApplyResult
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || len(res.Changed) != 0 || res.Backup != "" {
		t.Fatalf("code=%d %s", code, out)
	}
	if !strings.Contains(out, `"changed":[]`) {
		t.Errorf("changed must print as []: %s", out)
	}
	_, after := run(t, New(""), "", "get")
	if strings.TrimSpace(after) != strings.TrimSpace(state) {
		t.Errorf("get after apply = %s, want %s", after, state)
	}
}

func TestApplyRefusesValuesSecretsExtraProfilesAndLists(t *testing.T) {
	cases := map[string]string{
		"value":   `{"profiles":[{"name":"default","default":true,"values":{"x":"1"}}]}`,
		"secret":  `{"profiles":[{"name":"default","default":true,"secrets":{"token":"s3cret"}}]}`,
		"profile": `{"profiles":[{"name":"default","default":true},{"name":"work"}]}`,
		"name":    `{"profiles":[{"name":"work","default":true}]}`,
		"list":    `{"profiles":[],"lists":{"rules":[{"id":"1","values":{}}]}}`,
	}
	for name, in := range cases {
		code, out := run(t, New(""), in, "apply")
		if code == 0 || !strings.Contains(out, `"error"`) {
			t.Errorf("%s: code=%d %s", name, code, out)
		}
		if strings.Contains(out, "s3cret") {
			t.Errorf("%s: error output leaks a secret: %s", name, out)
		}
	}
}

func TestVerifyOKWhenEveryPermissionIsGranted(t *testing.T) {
	bin := fakeVerifyCLI(t, `echo '{"status":"success","data":[{"app":"Mail","ok":true,"status":"ok"},{"app":"Notes","ok":true,"status":"ok"},{"app":"Calendar","ok":true,"status":"ok"},{"app":"iCloud 드라이브","ok":true,"status":"ok"}]}'`)
	code, out := run(t, New(bin), "", "verify")
	var res climcp.ConfigVerifyResult
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || !res.OK {
		t.Fatalf("code=%d %s", code, out)
	}
	if res.Detail["Mail"] != "ok" {
		t.Errorf("detail = %v", res.Detail)
	}
}

func TestVerifyNotOKWithGuideWhenPermissionDenied(t *testing.T) {
	bin := fakeVerifyCLI(t, `echo '{"status":"success","data":[{"app":"Mail","ok":false,"status":"permission","hint":"시스템 설정 → 개인정보 보호 및 보안 → 자동화에서 Mail를 켜세요"},{"app":"Notes","ok":true,"status":"ok"}]}'`)
	code, out := run(t, New(bin), "", "verify")
	var res climcp.ConfigVerifyResult
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil {
		t.Fatalf("code=%d %s", code, out)
	}
	if res.OK {
		t.Fatalf("ok = true, want false: %s", out)
	}
	for _, want := range []string{"Mail: permission", "자동화", "tccutil reset AppleEvents"} {
		if !strings.Contains(res.Message, want) {
			t.Errorf("message lacks %q: %s", want, res.Message)
		}
	}
}

func TestVerifyNotOKWhenCLIFailsOrIsMissing(t *testing.T) {
	macOnly := fakeVerifyCLI(t, `echo '{"status":"error","error":{"code":"mac_only","message":"apple-cli는 맥에서만 동작합니다"}}'; exit 1`)
	for name, a := range map[string]*Adapter{"missing binary": New(""), "mac only": New(macOnly)} {
		code, out := run(t, a, "", "verify")
		var res climcp.ConfigVerifyResult
		if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.OK {
			t.Errorf("%s: code=%d %s", name, code, out)
		}
		if !strings.Contains(res.Message, "계정 키가 없다") {
			t.Errorf("%s: message lacks the guide: %s", name, res.Message)
		}
	}
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New(""))
}
