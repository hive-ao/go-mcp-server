// @author Seok Kyun. Choi.
// @since 2026-11-05
package config

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp/configtest"
)

const fixture = `# 내 설정
default:
  profile: work

profiles:
  work:
    host: https://api.dooray.com
    token: "tenantA:workToken"
    web: https://a.dooray.com
    fileHost: https://file.dooray.com   # 스키마 밖 키
  bot:
    host: https://api.dooray.com
    token: "tenantA:botToken"

admins:
  tenantA:
    adminToken: "adminA"
    adminHost: https://admin.example.com
  tenantB:
    adminToken: "adminB"

output:
  format: json            # 전역 키
cache:
  ttl_minutes: 60
`

const legacy = `dooray:
  host: https://api.dooray.com
  token: "tenantL:legacyToken"
  adminToken: "adminL"
  profile: default
output:
  format: human
`

func newAdapter(t *testing.T, content string) (*Adapter, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if content != "" {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	fixed := time.Date(2026, 11, 5, 9, 0, 0, 0, time.UTC)
	return &Adapter{Path: path, ExplicitPath: true, Now: func() time.Time { fixed = fixed.Add(time.Second); return fixed }}, path
}

func file(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func profileOf(st climcp.ConfigState, name string) *climcp.ConfigProfile {
	for i := range st.Profiles {
		if st.Profiles[i].Name == name {
			return &st.Profiles[i]
		}
	}
	return nil
}

func TestSchema(t *testing.T) {
	s := (&Adapter{}).Schema()
	if !s.Profiles || len(s.Lists) != 0 || len(s.Fields) != 4 {
		t.Fatalf("schema = %+v", s)
	}
	kinds := map[string]string{}
	for _, f := range s.Fields {
		kinds[f.Key] = f.Kind
	}
	if kinds["host"] != "text" || kinds["web"] != "text" || kinds["token"] != "secret" || kinds["admin_token"] != "secret" {
		t.Errorf("kinds = %v", kinds)
	}
}

func TestReadGetHasNoSecretsExportHas(t *testing.T) {
	a, _ := newAdapter(t, fixture)
	got, err := a.Read(false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Profiles) != 2 {
		t.Fatalf("profiles = %+v", got.Profiles)
	}
	work := profileOf(got, "work")
	if !work.Default || work.Values["host"] != "https://api.dooray.com" || work.Values["web"] != "https://a.dooray.com" {
		t.Errorf("work = %+v", work)
	}
	if strings.Join(work.SecretsSet, ",") != "token,admin_token" || work.Secrets != nil {
		t.Errorf("get의 비밀 = %+v", work)
	}
	if bot := profileOf(got, "bot"); bot.Default {
		t.Errorf("bot은 기본이 아니다")
	}

	exp, _ := a.Read(true)
	w := profileOf(exp, "work")
	if w.Secrets["token"] != "tenantA:workToken" || w.Secrets["admin_token"] != "adminA" {
		t.Errorf("export 비밀 = %+v", w.Secrets)
	}
}

func TestReadLegacyAsDefaultProfile(t *testing.T) {
	a, path := newAdapter(t, legacy)
	st, err := a.Read(true)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Profiles) != 1 || st.Profiles[0].Name != "default" || !st.Profiles[0].Default {
		t.Fatalf("legacy = %+v", st.Profiles)
	}
	if st.Profiles[0].Secrets["admin_token"] != "adminL" {
		t.Errorf("admin = %+v", st.Profiles[0].Secrets)
	}
	if file(t, path) != legacy {
		t.Error("읽기는 파일을 바꾸지 않는다")
	}
}

func TestApplyNoopWritesNothing(t *testing.T) {
	a, path := newAdapter(t, fixture)
	exp, _ := a.Read(true)
	res, err := a.Apply(exp)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Changed) != 0 || res.Backup != "" || file(t, path) != fixture {
		t.Fatalf("같은 입력은 아무것도 쓰지 않는다: %+v", res)
	}
	matches, _ := filepath.Glob(path + ".bak-*")
	if len(matches) != 0 {
		t.Errorf("백업이 생겼다: %v", matches)
	}
}

func TestApplyChangePreservesOutsideKeysAndIsIdempotent(t *testing.T) {
	a, path := newAdapter(t, fixture)
	st, _ := a.Read(true)
	profileOf(st, "work").Values["web"] = "https://new.dooray.com"
	profileOf(st, "work").Secrets["token"] = "tenantA:rotated"

	res, err := a.Apply(st)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(res.Changed, ",") != "profiles.work.web,profiles.work.token" {
		t.Errorf("changed = %v", res.Changed)
	}
	if res.Backup == "" || file(t, res.Backup) != fixture {
		t.Errorf("백업이 원본이어야 한다: %q", res.Backup)
	}
	out := file(t, path)
	for _, want := range []string{"# 내 설정", "fileHost: https://file.dooray.com", "# 스키마 밖 키", "tenantB:", "adminB", "adminHost: https://admin.example.com", "format: json", "ttl_minutes: 60", "https://new.dooray.com", "tenantA:rotated"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q가 보존·반영되지 않았다:\n%s", want, out)
		}
	}
	if strings.Contains(strings.Join(res.Changed, " "), "rotated") {
		t.Error("changed에 비밀 값이 있다")
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Errorf("권한 = %v", fi.Mode().Perm())
	}

	again, err := a.Apply(st)
	if err != nil || len(again.Changed) != 0 || again.Backup != "" {
		t.Fatalf("두 번째는 changed:[]·백업 없음이어야 한다: %+v %v", again, err)
	}
}

func TestApplyDeleteRenameAndDefault(t *testing.T) {
	a, path := newAdapter(t, fixture)
	st, _ := a.Read(true)
	// bot 삭제, work를 main으로 이름 바꾸기(비밀은 하이브가 보낸다), 기본은 main
	main := *profileOf(st, "work")
	main.Name = "main"
	main.Default = true
	next := climcp.ConfigState{Profiles: []climcp.ConfigProfile{main}}

	res, err := a.Apply(next)
	if err != nil {
		t.Fatal(err)
	}
	out := file(t, path)
	if strings.Contains(out, "  bot:") || strings.Contains(out, "  work:") {
		t.Errorf("삭제·이름 바꾸기가 반영되지 않았다:\n%s", out)
	}
	if !strings.Contains(out, "  main:") || !strings.Contains(out, "profile: main") {
		t.Errorf("새 이름·기본이 없다:\n%s", out)
	}
	if !strings.Contains(out, "tenantB:") {
		t.Errorf("다른 테넌트 admins가 사라졌다:\n%s", out)
	}
	joined := strings.Join(res.Changed, ",")
	for _, want := range []string{"profiles.main", "profiles.bot (삭제)", "profiles.work (삭제)", "default.profile"} {
		if !strings.Contains(joined, want) {
			t.Errorf("changed에 %q가 없다: %v", want, res.Changed)
		}
	}
}

func TestApplyChangeDefaultOnly(t *testing.T) {
	a, path := newAdapter(t, fixture)
	st, _ := a.Read(false) // 비밀 없음: 기존 값 유지
	profileOf(st, "work").Default = false
	profileOf(st, "bot").Default = true
	res, err := a.Apply(st)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(res.Changed, ",") != "default.profile" || !strings.Contains(file(t, path), "profile: bot") {
		t.Errorf("res=%+v\n%s", res, file(t, path))
	}
	if !strings.Contains(file(t, path), "workToken") {
		t.Error("빠진 비밀은 기존 값을 유지해야 한다")
	}
}

func TestApplyNewProfileNeedsToken(t *testing.T) {
	a, path := newAdapter(t, fixture)
	st, _ := a.Read(false)
	st.Profiles = append(st.Profiles, climcp.ConfigProfile{Name: "new", Values: map[string]string{"host": "https://x"}})
	if _, err := a.Apply(st); err == nil {
		t.Fatal("token 없는 새 프로필은 거부되어야 한다")
	}
	if file(t, path) != fixture {
		t.Error("오류일 때 파일이 바뀌었다")
	}
}

func TestApplyAdminTokenClearAndNewTenant(t *testing.T) {
	a, path := newAdapter(t, fixture)
	st, _ := a.Read(true)
	profileOf(st, "work").Secrets["admin_token"] = ""
	profileOf(st, "bot").Secrets["admin_token"] = ""
	if _, err := a.Apply(st); err != nil {
		t.Fatal(err)
	}
	out := file(t, path)
	if strings.Contains(out, "adminA") || !strings.Contains(out, "adminB") {
		t.Errorf("tenantA의 admin만 지워져야 한다:\n%s", out)
	}

	st.Profiles = append(st.Profiles, climcp.ConfigProfile{
		Name: "other", Values: map[string]string{},
		Secrets: map[string]string{"token": "tenantC:t", "admin_token": "tenantC:adm"},
	})
	if _, err := a.Apply(st); err != nil {
		t.Fatal(err)
	}
	if out = file(t, path); !strings.Contains(out, "tenantC:") || !strings.Contains(out, "tenantC:adm") {
		t.Errorf("새 테넌트 admin이 없다:\n%s", out)
	}
}

func TestApplyAdminTokenTenantMismatch(t *testing.T) {
	a, _ := newAdapter(t, fixture)
	st, _ := a.Read(true)
	profileOf(st, "work").Secrets["admin_token"] = "tenantZ:x"
	if _, err := a.Apply(st); err == nil {
		t.Fatal("회사가 다른 admin 토큰은 거부되어야 한다")
	}
}

func TestApplyMigratesLegacy(t *testing.T) {
	a, path := newAdapter(t, legacy)
	st, _ := a.Read(true)
	res, err := a.Apply(st)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Changed) == 0 || res.Backup == "" || file(t, res.Backup) != legacy {
		t.Fatalf("옛 파일은 옮겨 쓰고 백업해야 한다: %+v", res)
	}
	out := file(t, path)
	for _, want := range []string{"profiles:", "default:", "profile: default", "admins:", "tenantL:", "adminL", "format: human"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q 없음:\n%s", want, out)
		}
	}
	if strings.Contains(out, "dooray:\n  host") {
		t.Errorf("옛 키가 남았다:\n%s", out)
	}
	if again, _ := a.Apply(st); len(again.Changed) != 0 {
		t.Errorf("옮긴 뒤 같은 입력은 변화 없음: %+v", again)
	}
}

func TestApplyCreatesFileWith600(t *testing.T) {
	a, path := newAdapter(t, "")
	st := climcp.ConfigState{Profiles: []climcp.ConfigProfile{{
		Name: "work", Default: true, Values: map[string]string{},
		Secrets: map[string]string{"token": "t:x"},
	}}}
	res, err := a.Apply(st)
	if err != nil || res.Backup != "" || len(res.Changed) == 0 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Errorf("권한 = %v", fi.Mode().Perm())
	}
	out := file(t, path)
	if !strings.Contains(out, "host: https://api.dooray.com") {
		t.Errorf("기본 host가 없다:\n%s", out)
	}
}

func TestReadBrokenFile(t *testing.T) {
	a, _ := newAdapter(t, "profiles: [unterminated")
	if _, err := a.Read(false); err == nil {
		t.Fatal("깨진 YAML은 오류여야 한다")
	}
}

// fakeCLI writes a shell script standing in for dooray-cli.
func fakeCLI(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "dooray-cli")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestVerify(t *testing.T) {
	ok := fakeCLI(t, `echo "$@" > "$0.args"; echo '{"status":"success","data":{"name":"홍길동","id":"1"}}'`)
	a := &Adapter{Bin: ok, Path: "/x/config.yaml", ExplicitPath: true}
	res, err := a.Verify(context.Background(), "work")
	if err != nil || !res.OK || res.Detail["name"] != "홍길동" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	args, _ := os.ReadFile(ok + ".args")
	if got := strings.TrimSpace(string(args)); got != "--config /x/config.yaml --profile work member me --agent --json" {
		t.Errorf("args = %q", got)
	}

	bad := fakeCLI(t, `echo '{"status":"error","error":{"code":"auth","message":"401 Unauthorized"}}'; exit 1`)
	res, err = (&Adapter{Bin: bad}).Verify(context.Background(), "")
	if err != nil || res.OK || !strings.Contains(res.Message, "401") {
		t.Fatalf("연결 실패는 ok:false, 오류 아님: res=%+v err=%v", res, err)
	}
}

func TestRunConfigEndToEnd(t *testing.T) {
	a, _ := newAdapter(t, fixture)
	var out bytes.Buffer
	if code := climcp.RunConfig(context.Background(), a, []string{"get"}, strings.NewReader(""), &out); code != 0 {
		t.Fatalf("code=%d %s", code, out.String())
	}
	for _, secret := range []string{"workToken", "botToken", "adminA", "adminB"} {
		if strings.Contains(out.String(), secret) {
			t.Errorf("get 출력에 비밀 %q가 있다", secret)
		}
	}
	out.Reset()
	climcp.RunConfig(context.Background(), a, []string{"export"}, strings.NewReader(""), &out)
	if !strings.Contains(out.String(), "tenantA:workToken") {
		t.Errorf("export에 비밀이 없다: %s", out.String())
	}
}

func TestRenderEqualsApplyOnEmptyFile(t *testing.T) {
	st := climcp.ConfigState{Profiles: []climcp.ConfigProfile{
		{Name: "work", Default: true, Values: map[string]string{"host": "https://api.dooray.com"}, Secrets: map[string]string{"token": "tenantA:t1", "admin_token": "tenantA:ad"}},
		{Name: "bot", Values: map[string]string{"host": "https://api.dooray.com"}, Secrets: map[string]string{"token": "tenantB:t2"}},
	}}
	path := filepath.Join(t.TempDir(), "config.yaml")
	a := &Adapter{Path: path}
	got, err := a.Render(st)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("Render가 파일을 만들었다")
	}
	if _, err := a.Apply(st); err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile(path)
	if string(got) != string(want) {
		t.Fatalf("Render != Apply\n%s\n---\n%s", got, want)
	}
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, &Adapter{}, climcp.KeyAuth("token", "admin_token"))
}
