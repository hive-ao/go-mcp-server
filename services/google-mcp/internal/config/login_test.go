// @author Seok Kyun. Choi.
// @since 2026-12-23
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"gopkg.in/yaml.v3"
)

// hiveCLI answers like google-cli: `auth builtin` with the given answer, and for
// each profile `auth export` with the token and builtin_client of its account.
func hiveCLI(t *testing.T, builtin string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "google-cli")
	script := `#!/bin/sh
echo "$@" >> "$0.calls"
p=default
prev=
for a in "$@"; do
  [ "$prev" = "--profile" ] && p="$a"
  prev="$a"
done
case "$*" in
  *"auth builtin"*) echo '{"status":"success","data":BUILTIN}' ;;
  *"auth export"*)
    b=true
    [ -f "$0.ownclient" ] && b=false
    echo "{\"status\":\"success\",\"data\":{\"refresh_token\":\"rt-$p\",\"builtin_client\":$b}}" ;;
  *) echo '{"status":"success","data":{}}' ;;
esac
`
	if err := os.WriteFile(bin, []byte(strings.Replace(script, "BUILTIN", builtin, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

const (
	open   = `{"builtinClientReady":true,"readyServices":["docs"]}`
	closed = `{"builtinClientReady":false,"readyServices":[],"notReadyReason":"unreachable"}`
)

type written struct {
	RefreshToken  string            `yaml:"refresh_token"`
	BuiltinClient bool              `yaml:"builtin_client"`
	Scopes        map[string]string `yaml:"scopes"`
}

func parse(t *testing.T, raw string) (def written, profiles map[string]written) {
	t.Helper()
	var f struct {
		Default  written            `yaml:"default"`
		Profiles map[string]written `yaml:"profiles"`
	}
	if err := yaml.Unmarshal([]byte(raw), &f); err != nil {
		t.Fatalf("%v\n%s", err, raw)
	}
	return f.Default, f.Profiles
}

func TestSchemaSaysWhetherTheLoginIsOpen(t *testing.T) {
	login := New(hiveCLI(t, open), "").Schema().Auth[0]
	if !login.Ready || !slices.Equal(login.ReadyServices, []string{"docs"}) || login.NotReadyReason != "" {
		t.Errorf("open: %+v", login)
	}
	login = New(hiveCLI(t, closed), "").Schema().Auth[0]
	if login.Ready || len(login.ReadyServices) != 0 || login.NotReadyReason != "unreachable" {
		t.Errorf("closed: %+v", login)
	}
}

// A CLI that can finish the login in another browser is told on the Hive Cloud
// login only, open or not; otherwise the schema has no such key at all.
func TestSchemaSaysTheLoginReturnsToAnotherBrowser(t *testing.T) {
	schema := func(bin string) string {
		t.Helper()
		data, err := json.Marshal(New(bin, "").Schema())
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	with := func(answer, webReturn string) string {
		return strings.TrimSuffix(answer, "}") + `,"webReturn":` + webReturn + "}"
	}
	for name, answer := range map[string]string{"open": open, "closed": closed} {
		old := schema(hiveCLI(t, answer))
		if strings.Contains(old, "web_return") {
			t.Errorf("%s, older CLI: %s", name, old)
		}
		if got := schema(hiveCLI(t, with(answer, "false"))); got != old {
			t.Errorf("%s, false:\n%s\n%s", name, got, old)
		}
		bin := hiveCLI(t, with(answer, "true"))
		if login := New(bin, "").Schema().Auth[0]; login.Label != climcp.HiveLoginLabel || !login.WebReturn {
			t.Errorf("%s, true: %+v", name, login)
		}
		// Exactly one method gains the key and nothing else changes, the
		// standard number and the other methods included.
		got := schema(bin)
		if strings.Count(got, `,"web_return":true`) != 1 || strings.Replace(got, `,"web_return":true`, "", 1) != old {
			t.Errorf("%s, true:\n%s\n%s", name, got, old)
		}
	}
	for name, bin := range map[string]string{"no CLI": "", "missing CLI": filepath.Join(t.TempDir(), "none")} {
		if got := schema(bin); strings.Contains(got, "web_return") {
			t.Errorf("%s: %s", name, got)
		}
	}
}

// Two accounts that logged in come out of export with their own tokens, and a
// process given only HIVE_CLI_CONFIG marks both as Hive Cloud logins, even
// while the login is not reachable and without asking the CLI.
func TestTwoLoginProfilesTravelThroughHive(t *testing.T) {
	bin := hiveCLI(t, open)
	path := filepath.Join(t.TempDir(), "config.yaml")
	a := New(bin, path)
	in := climcp.ConfigState{Profiles: []climcp.ConfigProfile{
		{Name: "default", Default: true, Values: map[string]string{"scope_docs": "write", "scope_tasks": "readonly"}},
		{Name: "work", Values: map[string]string{"scope_docs": "write", "scope_tasks": "readonly"}},
	}}
	if _, err := a.Apply(in); err != nil {
		t.Fatal(err)
	}
	st, err := a.Read(true)
	if err != nil || len(st.Profiles) != 2 {
		t.Fatalf("%v %+v", err, st)
	}
	for _, p := range st.Profiles {
		if p.Secrets["refresh_token"] != "rt-"+p.Name {
			t.Errorf("%s: token %q", p.Name, p.Secrets["refresh_token"])
		}
	}

	sent, _ := json.Marshal(st)
	t.Setenv("HOME", t.TempDir())
	t.Setenv(climcp.RuntimeConfigEnv, string(sent))
	t.Setenv("GOOGLE_CLI_CONFIG_DATA", "")
	offline := hiveCLI(t, closed)
	if _, err := climcp.ApplyRuntimeConfig(New(offline, ""), "GOOGLE_CLI_CONFIG_DATA"); err != nil {
		t.Fatal(err)
	}
	def, profiles := parse(t, os.Getenv("GOOGLE_CLI_CONFIG_DATA"))
	for name, p := range map[string]written{"default": def, "work": profiles["work"]} {
		if p.RefreshToken != "rt-"+name || !p.BuiltinClient {
			t.Errorf("%s: %+v", name, p)
		}
		if p.Scopes["docs"] != "write" || p.Scopes["tasks"] != "readonly" {
			t.Errorf("%s scopes: %+v", name, p.Scopes)
		}
	}
	if calls, _ := os.ReadFile(offline + ".calls"); len(calls) != 0 {
		t.Errorf("starting with tokens asked the CLI: %s", calls)
	}
}

// A token of a client the configuration does not name cannot be used elsewhere
// and must not be taken for a Hive Cloud one.
func TestExportLeavesATokenOfAnUnnamedClient(t *testing.T) {
	bin := hiveCLI(t, open)
	if err := os.WriteFile(bin+".ownclient", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	a := New(bin, filepath.Join(t.TempDir(), "config.yaml"))
	if _, err := a.Apply(climcp.ConfigState{Profiles: []climcp.ConfigProfile{{Name: "work"}}}); err != nil {
		t.Fatal(err)
	}
	st, err := a.Read(true)
	if err != nil || len(st.Profiles) != 1 || st.Profiles[0].Secrets["refresh_token"] != "" {
		t.Fatalf("%v %+v", err, st)
	}
}
