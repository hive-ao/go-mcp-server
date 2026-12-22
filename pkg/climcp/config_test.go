// @author Seok Kyun. Choi.
// @since 2026-11-05
package climcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fakeAdapter struct {
	applied   *ConfigState
	verifyArg string
	readErr   error
}

func (f *fakeAdapter) Schema() ConfigSchema {
	return ConfigSchema{Profiles: true, Fields: []ConfigField{{Key: "token", Label: "토큰", Kind: "secret", Required: true}}}
}

func (f *fakeAdapter) Read(withSecrets bool) (ConfigState, error) {
	if f.readErr != nil {
		return ConfigState{}, f.readErr
	}
	p := ConfigProfile{Name: "work", Default: true, Values: map[string]string{"host": "h"}, SecretsSet: []string{"token"}}
	// A misbehaving adapter leaks the secret even for get; the framework must strip it.
	p.Secrets = map[string]string{"token": "SECRET"}
	return ConfigState{Profiles: []ConfigProfile{p}}, nil
}

func (f *fakeAdapter) Apply(st ConfigState) (ConfigApplyResult, error) {
	f.applied = &st
	return ConfigApplyResult{}, nil
}

func (f *fakeAdapter) Verify(_ context.Context, profile string) (ConfigVerifyResult, error) {
	f.verifyArg = profile
	return ConfigVerifyResult{OK: false, Message: "연결 실패"}, nil
}

func run(t *testing.T, a ConfigAdapter, stdin string, args ...string) (int, map[string]any, string) {
	t.Helper()
	var out bytes.Buffer
	code := RunConfig(context.Background(), a, args, strings.NewReader(stdin), &out)
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatalf("출력이 JSON이 아니다: %q", out.String())
	}
	return code, m, out.String()
}

func TestRunConfigSchemaHasStandardAndEmptyLists(t *testing.T) {
	code, m, _ := run(t, &fakeAdapter{}, "", "schema")
	if code != 0 || m["standard"] != float64(1) || m["profiles"] != true {
		t.Fatalf("schema = %d %v", code, m)
	}
	if l, ok := m["lists"].([]any); !ok || len(l) != 0 {
		t.Fatalf("lists는 빈 배열이어야 한다: %v", m["lists"])
	}
}

func TestRunConfigGetHidesSecretsExportKeepsThem(t *testing.T) {
	_, _, getOut := run(t, &fakeAdapter{}, "", "get")
	if strings.Contains(getOut, "SECRET") {
		t.Fatalf("get에 비밀 값이 있다: %s", getOut)
	}
	if !strings.Contains(getOut, `"secrets_set":["token"]`) {
		t.Fatalf("get에 secrets_set이 없다: %s", getOut)
	}
	_, _, exportOut := run(t, &fakeAdapter{}, "", "export")
	if !strings.Contains(exportOut, "SECRET") {
		t.Fatalf("export에 비밀 값이 없다: %s", exportOut)
	}
}

func TestRunConfigApplyReadsStdinAndEmptyChanged(t *testing.T) {
	a := &fakeAdapter{}
	code, m, _ := run(t, a, `{"profiles":[{"name":"a","default":true,"values":{},"secrets":{"token":"t"}}]}`, "apply")
	if code != 0 || a.applied == nil || a.applied.Profiles[0].Secrets["token"] != "t" {
		t.Fatalf("apply 입력이 전달되지 않았다: %d %+v", code, a.applied)
	}
	if c, ok := m["changed"].([]any); !ok || len(c) != 0 || m["backup"] != "" {
		t.Fatalf("apply 출력 = %v", m)
	}
}

func TestRunConfigApplyRejectsBadInput(t *testing.T) {
	cases := map[string]string{
		"빈 입력":    "",
		"JSON 아님": "{",
		"이름 없음":   `{"profiles":[{"name":""}]}`,
		"이름 겹침":   `{"profiles":[{"name":"a"},{"name":"a"}]}`,
		"기본 둘":    `{"profiles":[{"name":"a","default":true},{"name":"b","default":true}]}`,
	}
	for name, in := range cases {
		a := &fakeAdapter{}
		code, m, _ := run(t, a, in, "apply")
		if code == 0 || a.applied != nil {
			t.Errorf("%s: 거부되어야 한다 (code=%d)", name, code)
		}
		if _, ok := m["error"].(map[string]any); !ok {
			t.Errorf("%s: error 객체가 없다: %v", name, m)
		}
	}
}

func TestRunConfigVerifyFailureIsExitZero(t *testing.T) {
	a := &fakeAdapter{}
	code, m, _ := run(t, a, "", "verify", "--profile", "bot")
	if code != 0 || m["ok"] != false || a.verifyArg != "bot" {
		t.Fatalf("verify = %d %v profile=%q", code, m, a.verifyArg)
	}
}

func TestRunConfigErrors(t *testing.T) {
	if code, _, _ := run(t, &fakeAdapter{}, "", "bogus"); code != 2 {
		t.Errorf("알 수 없는 하위 명령 code=%d", code)
	}
	code, m, _ := run(t, &fakeAdapter{readErr: errors.New("깨진 파일")}, "", "get")
	if code != 1 || m["error"].(map[string]any)["code"] != "error" {
		t.Errorf("어댑터 오류 = %d %v", code, m)
	}
	code, m, _ = run(t, &fakeAdapter{readErr: &ConfigError{"parse", "x"}}, "", "get")
	if code != 1 || m["error"].(map[string]any)["code"] != "parse" {
		t.Errorf("ConfigError 코드 = %d %v", code, m)
	}
}

func TestExtractFlag(t *testing.T) {
	v, rest := ExtractFlag([]string{"--config", "/x", "get"}, "config")
	if v != "/x" || len(rest) != 1 || rest[0] != "get" {
		t.Errorf("= %q %v", v, rest)
	}
	v, rest = ExtractFlag([]string{"verify", "--config=/y"}, "config")
	if v != "/y" || len(rest) != 1 {
		t.Errorf("= %q %v", v, rest)
	}
}

func TestBackupFileAndWriteAtomic(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "sub", "c.yaml")
	if b, err := BackupFile(p, time.Now()); err != nil || b != "" {
		t.Fatalf("없는 파일 백업 = %q %v", b, err)
	}
	if err := WriteFileAtomic(p, []byte("a")); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
		t.Errorf("새 파일 권한 = %v", fi.Mode().Perm())
	}
	b, err := BackupFile(p, time.Date(2026, 11, 5, 1, 2, 3, 0, time.UTC))
	if err != nil || !strings.HasSuffix(b, ".bak-20261105010203") {
		t.Fatalf("백업 = %q %v", b, err)
	}
	if got, _ := os.ReadFile(b); string(got) != "a" {
		t.Errorf("백업 내용 = %q", got)
	}
}

func TestSchemaAuthIsAlwaysAnArray(t *testing.T) {
	_, _, out := run(t, &fakeAdapter{}, "", "schema")
	if !strings.Contains(out, `"auth":[]`) {
		t.Errorf("auth가 없으면 빈 배열이어야 한다: %s", out)
	}
	_, _, out = run(t, &YAMLConfig{Auth: []ConfigAuth{{Method: AuthLogin}}}, "", "schema")
	if !strings.Contains(out, `"auth":[{"method":"login","fields":[],"ready":false}]`) {
		t.Errorf("fields는 빈 배열이어야 한다: %s", out)
	}
}

func TestReadyLoginLetsItsUnaskedRequiredFieldsStayEmpty(t *testing.T) {
	secret := func(key string) YAMLField {
		return YAMLField{ConfigField: ConfigField{Key: key, Kind: "secret", Required: true}}
	}
	host := YAMLField{ConfigField: ConfigField{Key: "host", Kind: "text", Required: true}}
	login := func(ready bool, fields ...string) ConfigAuth {
		return ConfigAuth{Method: AuthLogin, Fields: fields, Fills: []string{"token"}, Ready: ready}
	}
	key := KeyAuth("client_id", "token")
	profile := func(values map[string]string) ConfigState {
		return ConfigState{Profiles: []ConfigProfile{{Name: "work", Values: values}}}
	}
	withHost := profile(map[string]string{"host": "h"})

	for _, c := range []struct {
		name string
		auth []ConfigAuth
		st   ConfigState
		ok   bool
	}{
		{"준비된 로그인", []ConfigAuth{login(true), key}, withHost, true},
		{"준비 안 된 로그인", []ConfigAuth{login(false), key}, withHost, false},
		{"로그인 없음", []ConfigAuth{key}, withHost, false},
		{"로그인이 묻는 칸은 필수", []ConfigAuth{login(true, "client_id"), key}, withHost, false},
		{"어느 방식에도 없는 칸은 필수", []ConfigAuth{login(true), key}, profile(nil), false},
	} {
		y := &YAMLConfig{Layout: LayoutProfilesOnly, Auth: c.auth, Path: filepath.Join(t.TempDir(), "c.yaml"),
			Fields: []YAMLField{host, secret("client_id"), secret("token")}}
		_, renderErr := y.Render(c.st)
		_, applyErr := y.Apply(c.st)
		if (renderErr == nil) != c.ok || (applyErr == nil) != c.ok {
			t.Errorf("%s: render=%v apply=%v, ok=%v", c.name, renderErr, applyErr, c.ok)
		}
	}
}
