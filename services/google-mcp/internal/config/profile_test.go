// @author Seok Kyun. Choi.
// @since 2026-12-22
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"gopkg.in/yaml.v3"
)

// loginCLI answers like google-cli. ready is the answer to `auth builtin`. A
// login is a file .token-<profile> (or .token- without --profile) next to the
// script; with .rotated-<profile> the CLI says the configured token is stale.
func loginCLI(t *testing.T, ready bool) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "google-cli")
	script := `#!/bin/sh
echo "$@" >> "$0.calls"
p=
prev=
for a in "$@"; do
  [ "$prev" = "--profile" ] && p="$a"
  prev="$a"
done
case "$*" in
  *"auth builtin"*) echo '{"status":"success","data":{"builtinClientReady":READY}}' ;;
  *"auth status --verify"*) echo '{"status":"success","data":{"loggedIn":true}}' ;;
  *"auth status"*)
    r=false
    [ -f "$0.rotated-$p" ] && r=true
    echo "{\"status\":\"success\",\"data\":{\"refreshTokenRotated\":$r}}" ;;
  *"auth export"*)
    if [ -f "$0.token-$p" ]; then
      o=true
      [ -f "$0.ownclient-$p" ] && o=false
      echo "{\"status\":\"success\",\"data\":{\"refresh_token\":\"$(cat "$0.token-$p")\",\"builtin_client\":$o}}"
    else
      echo '{"status":"error","error":{"code":"auth","message":"no token"}}'; exit 2
    fi ;;
  *) echo '{"status":"error","error":{"code":"error","message":"unknown"}}'; exit 1 ;;
esac
`
	answer := "false"
	if ready {
		answer = "true"
	}
	if err := os.WriteFile(bin, []byte(strings.Replace(script, "READY", answer, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func login(t *testing.T, bin, profile, token string) {
	t.Helper()
	if err := os.WriteFile(bin+".token-"+profile, []byte(token), 0o600); err != nil {
		t.Fatal(err)
	}
}

type fileProfile struct {
	ClientID      string            `yaml:"client_id"`
	ClientSecret  string            `yaml:"client_secret"`
	RefreshToken  string            `yaml:"refresh_token"`
	BuiltinClient bool              `yaml:"builtin_client"`
	Profile       string            `yaml:"profile"`
	Scopes        map[string]string `yaml:"scopes"`
}

type file struct {
	Default  fileProfile            `yaml:"default"`
	Profiles map[string]fileProfile `yaml:"profiles"`
}

func readFile(t *testing.T, path string) (file, string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f file
	if err := yaml.Unmarshal(raw, &f); err != nil {
		t.Fatalf("%v\n%s", err, raw)
	}
	return f, string(raw)
}

func state(t *testing.T, a climcp.ConfigAdapter, sub string) (map[string]climcp.ConfigProfile, climcp.ConfigState) {
	t.Helper()
	code, out := run(t, a, "", sub)
	var st climcp.ConfigState
	if code != 0 || json.Unmarshal([]byte(out), &st) != nil {
		t.Fatalf("%s: code=%d %s", sub, code, out)
	}
	byName := map[string]climcp.ConfigProfile{}
	for _, p := range st.Profiles {
		byName[p.Name] = p
	}
	return byName, st
}

func applyState(t *testing.T, a climcp.ConfigAdapter, st climcp.ConfigState) climcp.ConfigApplyResult {
	t.Helper()
	b, _ := json.Marshal(st)
	code, out := run(t, a, string(b), "apply")
	var res climcp.ConfigApplyResult
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil {
		t.Fatalf("apply: code=%d %s", code, out)
	}
	return res
}

const threeProfiles = `# keep-me
default:
  client_id: app-d
  client_secret: cs-d
  refresh_token: rt-d
  timeout: 30
  scopes:
    gmail: readonly
profiles:
  work:
    client_id: app-w
    client_secret: cs-w
    refresh_token: rt-w
    note: keep-work
  shared:
    builtin_client: true
    refresh_token: rt-s
    scopes:
      chat: readonly
`

func TestApplyOneProfileLeavesTheOthers(t *testing.T) {
	for _, target := range []string{"default", "work", "shared"} {
		path := writeConfig(t, threeProfiles)
		a := New(loginCLI(t, true), path)
		before, _ := readFile(t, path)
		_, st := state(t, a, "export")
		for i := range st.Profiles {
			if st.Profiles[i].Name == target {
				st.Profiles[i].Values["scope_calendar"] = "readonly"
			}
		}
		res := applyState(t, a, st)
		if len(res.Changed) != 1 || res.Changed[0] != "profiles."+target+".scope_calendar" {
			t.Errorf("%s: changed = %v", target, res.Changed)
		}
		after, raw := readFile(t, path)
		for _, c := range []struct {
			name     string
			old, now fileProfile
		}{{"default", before.Default, after.Default}, {"work", before.Profiles["work"], after.Profiles["work"]}, {"shared", before.Profiles["shared"], after.Profiles["shared"]}} {
			if c.name == target {
				delete(c.now.Scopes, "calendar")
				if len(c.old.Scopes) == 0 {
					c.old.Scopes, c.now.Scopes = nil, nil
				}
			}
			old, _ := yaml.Marshal(c.old)
			now, _ := yaml.Marshal(c.now)
			if string(old) != string(now) {
				t.Errorf("%s 바꿈 → %s가 달라졌다:\n%s", target, c.name, raw)
			}
		}
		if !strings.Contains(raw, "# keep-me") || !strings.Contains(raw, "note: keep-work") {
			t.Errorf("주석·모르는 키가 사라졌다:\n%s", raw)
		}
	}
}

func TestSharedAppProfileLogsInAndExportsOnlyItsToken(t *testing.T) {
	path := writeConfig(t, threeProfiles)
	bin := loginCLI(t, true)
	a := New(bin, path)
	_, st := state(t, a, "export")
	st.Profiles = append(st.Profiles, climcp.ConfigProfile{Name: "mine", Values: map[string]string{"client_id": "", "scope_gmail": "readonly"}})
	applyState(t, a, st)
	f, raw := readFile(t, path)
	if p := f.Profiles["mine"]; !p.BuiltinClient || p.ClientID != "" || p.RefreshToken != "" || p.Scopes["gmail"] != "readonly" {
		t.Fatalf("shared app profile:\n%s", raw)
	}
	if strings.Contains(raw, `"true"`) {
		t.Errorf("builtin_client must be a YAML bool:\n%s", raw)
	}

	login(t, bin, "mine", "rt-login")
	got, exported := state(t, a, "export")
	if got["mine"].Secrets["refresh_token"] != "rt-login" {
		t.Fatalf("mine = %+v", got["mine"])
	}
	for name, want := range map[string]string{"default": "rt-d", "work": "rt-w", "shared": "rt-s"} {
		if got[name].Secrets["refresh_token"] != want {
			t.Errorf("%s token = %q", name, got[name].Secrets["refresh_token"])
		}
	}

	// The export runs a server from HIVE_CLI_CONFIG with an empty HOME.
	home := t.TempDir()
	t.Setenv("HOME", home)
	b, _ := json.Marshal(exported)
	t.Setenv(climcp.RuntimeConfigEnv, string(b))
	t.Setenv("GOOGLE_CLI_CONFIG_DATA", "")
	if _, err := climcp.ApplyRuntimeConfig(New(bin, ""), "GOOGLE_CLI_CONFIG_DATA"); err != nil {
		t.Fatal(err)
	}
	var data file
	if err := yaml.Unmarshal([]byte(os.Getenv("GOOGLE_CLI_CONFIG_DATA")), &data); err != nil {
		t.Fatal(err)
	}
	if p := data.Profiles["mine"]; !p.BuiltinClient || p.RefreshToken != "rt-login" || p.ClientID != "" {
		t.Errorf("mine = %+v", p)
	}
	if p := data.Profiles["work"]; p.BuiltinClient || p.ClientID != "app-w" || p.RefreshToken != "rt-w" {
		t.Errorf("work = %+v", p)
	}
	if data.Default.RefreshToken != "rt-d" || data.Default.BuiltinClient {
		t.Errorf("default = %+v", data.Default)
	}
	if left, _ := os.ReadDir(home); len(left) != 0 {
		t.Errorf("HOME has new files: %v", left)
	}
}

func TestLoginAgainExportsTheNewToken(t *testing.T) {
	path := writeConfig(t, threeProfiles)
	bin := loginCLI(t, true)
	login(t, bin, "work", "rt-new")
	if err := os.WriteFile(bin+".rotated-work", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got, _ := state(t, New(bin, path), "export")
	if got["work"].Secrets["refresh_token"] != "rt-new" || got["default"].Secrets["refresh_token"] != "rt-d" {
		t.Errorf("work = %q default = %q", got["work"].Secrets["refresh_token"], got["default"].Secrets["refresh_token"])
	}
	if _, out := run(t, New(bin, path), "", "get"); strings.Contains(out, "rt-") {
		t.Errorf("get prints a token: %s", out)
	}
}

func TestOldShapesStillWork(t *testing.T) {
	// The apply input of the profile-less layout, on an empty and on an
	// existing file.
	in := `{"profiles":[{"name":"default","default":true,"values":{"client_id":"app-1.apps.googleusercontent.com","scope_gmail":"readonly"},"secrets":{"client_secret":"s3cret-value","refresh_token":"rt-old-value"}}]}`
	for _, content := range []string{"", sample} {
		path := writeConfig(t, content)
		a := New(loginCLI(t, true), path)
		if code, out := run(t, a, in, "apply"); code != 0 {
			t.Fatalf("code=%d %s", code, out)
		}
		f, raw := readFile(t, path)
		if f.Default.ClientID != "app-1.apps.googleusercontent.com" || f.Default.BuiltinClient || f.Profiles != nil || strings.Contains(raw, "profile:") {
			t.Errorf("file:\n%s", raw)
		}
	}
}

func TestDefaultProfileKeyWithoutAnEntryIsKept(t *testing.T) {
	path := writeConfig(t, "default:\n  profile: acme\n  client_id: c\n  client_secret: s\n  refresh_token: r\n")
	bin := loginCLI(t, true)
	a := New(bin, path)
	got, st := state(t, a, "export")
	if len(got) != 1 || !got["default"].Default {
		t.Fatalf("export = %+v", got)
	}
	if res := applyState(t, a, st); len(res.Changed) != 0 {
		t.Errorf("changed = %v", res.Changed)
	}
	if strings.Contains(calls(bin), "--profile") {
		t.Errorf("the aliased profile is reached without --profile: %s", calls(bin))
	}
	if code, out := run(t, a, "", "verify", "--profile", "default"); code != 0 || !strings.Contains(out, `"ok":true`) {
		t.Fatalf("verify: code=%d %s", code, out)
	}
	if strings.Contains(calls(bin), "--profile") {
		t.Errorf("verify passed --profile: %s", calls(bin))
	}
}

const sharingEntry = `default:
  client_id: app-d
  client_secret: cs-d
  refresh_token: rt-d
  scopes:
    gmail: readonly
profiles:
  alt:
    refresh_token: rt-a
`

func TestEntrySharingTheDefaultClientKeepsIt(t *testing.T) {
	path := writeConfig(t, sharingEntry)
	a := New(loginCLI(t, true), path)
	got, st := state(t, a, "export")
	if p := got["alt"]; p.Values["client_id"] != "app-d" || p.Secrets["client_secret"] != "cs-d" || p.Values["scope_gmail"] != "readonly" {
		t.Fatalf("alt = %+v", p)
	}
	if res := applyState(t, a, st); len(res.Changed) != 0 {
		t.Fatalf("changed = %v", res.Changed)
	}
	for i := range st.Profiles {
		if st.Profiles[i].Name == "default" {
			st.Profiles[i].Values["client_id"] = "app-new"
		}
	}
	applyState(t, a, st)
	f, raw := readFile(t, path)
	p := f.Profiles["alt"]
	if p.ClientID != "app-d" || p.ClientSecret != "cs-d" || p.BuiltinClient || p.Scopes["gmail"] != "readonly" || f.Default.ClientID != "app-new" {
		t.Errorf("alt must keep the client it had:\n%s", raw)
	}
}

func TestFillingAClientDropsBuiltinAndDeletingDropsTheProfile(t *testing.T) {
	path := writeConfig(t, threeProfiles)
	a := New(loginCLI(t, true), path)
	_, st := state(t, a, "export")
	for i := range st.Profiles {
		if st.Profiles[i].Name == "shared" {
			st.Profiles[i].Values["client_id"] = "app-s"
			st.Profiles[i].Secrets["client_secret"] = "cs-s"
		}
	}
	applyState(t, a, st)
	if f, raw := readFile(t, path); f.Profiles["shared"].BuiltinClient || f.Profiles["shared"].ClientID != "app-s" {
		t.Errorf("shared:\n%s", raw)
	}

	// A default section on the shared app disappears when it is removed.
	path = writeConfig(t, "default:\n  builtin_client: true\nprofiles:\n  work:\n    client_id: w\n    client_secret: s\n")
	a = New(loginCLI(t, true), path)
	got, st := state(t, a, "get")
	if _, ok := got["default"]; !ok {
		t.Fatalf("a shared app profile without a token is a profile: %+v", got)
	}
	st.Profiles = []climcp.ConfigProfile{got["work"]}
	applyState(t, a, st)
	if got, _ := state(t, a, "get"); len(got) != 1 {
		t.Errorf("profiles = %+v", got)
	}
}

func TestSharedAppNotReady(t *testing.T) {
	old := filepath.Join(t.TempDir(), "google-cli")
	if err := os.WriteFile(old, []byte("#!/bin/sh\necho 'Usage: google-cli auth'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, bin := range map[string]string{"no app": loginCLI(t, false), "old CLI": old, "no CLI": ""} {
		path := filepath.Join(t.TempDir(), "config.yaml")
		a := New(bin, path)
		code, out := run(t, a, "", "schema")
		var s climcp.ConfigSchema
		if code != 0 || json.Unmarshal([]byte(out), &s) != nil || s.Auth[0].Ready || !s.Auth[1].Ready {
			t.Errorf("%s: code=%d %s", name, code, out)
		}
		in := `{"profiles":[{"name":"p","values":{"client_id":""}}]}`
		if code, _ := run(t, a, in, "apply"); code == 0 {
			t.Errorf("%s: a profile without a client must be refused", name)
		}
		// An own client still waits for its login.
		in = `{"profiles":[{"name":"p","values":{"client_id":"c"},"secrets":{"client_secret":"s"}}]}`
		if code, out := run(t, a, in, "apply"); code != 0 {
			t.Errorf("%s: own client before login: %s", name, out)
		}
	}
}

func TestEmptyConfigurationHasNoProfile(t *testing.T) {
	a := New(loginCLI(t, true), filepath.Join(t.TempDir(), "config.yaml"))
	if got, _ := state(t, a, "export"); len(got) != 0 {
		t.Errorf("profiles = %+v", got)
	}
}

func TestVerifyChecksOnlyTheChosenProfile(t *testing.T) {
	path := writeConfig(t, "default:\n  client_id: c\nprofiles:\n  app:\n    builtin_client: true\n    refresh_token: rt-app\n  bare:\n    builtin_client: true\n")
	bin := loginCLI(t, true)
	a := New(bin, path)
	for profile, missing := range map[string]string{"app": "", "bare": "refresh_token", "": "client_secret, refresh_token"} {
		args := []string{"verify"}
		if profile != "" {
			args = append(args, "--profile", profile)
		}
		code, out := run(t, a, "", args...)
		var res climcp.ConfigVerifyResult
		if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.OK != (missing == "") {
			t.Fatalf("%q: code=%d %s", profile, code, out)
		}
		if missing != "" && !strings.HasPrefix(res.Message, "비어 있는 칸: "+missing+"\n") {
			t.Errorf("%q: %s", profile, res.Message)
		}
		if strings.Contains(out, "rt-app") {
			t.Errorf("verify prints a token: %s", out)
		}
	}
	if got := calls(bin); !strings.Contains(got, "--profile app auth status --verify") || strings.Contains(got, "auth builtin") {
		t.Errorf("calls = %q", got)
	}
}
