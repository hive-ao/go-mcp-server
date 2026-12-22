// @author Seok Kyun. Choi.
// @since 2026-11-06
package config

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp/configtest"
)

// fakeDiskman mimics `diskman --agent clean --rules`: it reads
// $XDG_CONFIG_HOME/diskman/rules.yaml and warns when the file contains "BAD".
const fakeDiskman = `#!/bin/sh
f="$XDG_CONFIG_HOME/diskman/rules.yaml"
if [ -f "$f" ] && grep -q BAD "$f"; then
  echo '{"ok":true,"data":[{"id":"x","source":"builtin"}],"warnings":["rules.yaml: invalid group BAD"]}'
else
  echo '{"ok":true,"data":[{"id":"a","source":"builtin"},{"id":"b","source":"builtin"},{"id":"mine","source":"user"}]}'
fi
`

const rulesFixture = `# my rules
- id: mine
  name: 내 규칙   # keep this comment
  group: safe
  paths:
    - ~/tmp/mine
  action: contents
  reason: 임시
- id: go-build-cache
  group: safe
  action: contents
  paths: [~/x]
  reason: r
  disabled: true
`

const configFixture = `# settings
stale:
  enabled: true
  older_than: 180d
agent:
  detect_env: [CLAUDECODE]  # guard
  delete_requires_tty: true
clean:
  exclude: ["keep*"]
`

func setup(t *testing.T, rules, cfg string) (*Adapter, string) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "dm")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "diskman")
	if err := os.WriteFile(bin, []byte(fakeDiskman), 0o755); err != nil {
		t.Fatal(err)
	}
	if rules != "" {
		os.WriteFile(filepath.Join(dir, rulesFile), []byte(rules), 0o600)
	}
	if cfg != "" {
		os.WriteFile(filepath.Join(dir, configFile), []byte(cfg), 0o600)
	}
	at := time.Date(2026, 11, 6, 9, 0, 0, 0, time.UTC)
	a := New(bin, dir)
	a.Now = func() time.Time { at = at.Add(time.Second); return at }
	return a, dir
}

func run(t *testing.T, a *Adapter, stdin string, args ...string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := climcp.RunConfig(context.Background(), a, args, strings.NewReader(stdin), &out)
	return code, out.String()
}

func get(t *testing.T, a *Adapter) climcp.ConfigState {
	t.Helper()
	code, out := run(t, a, "", "get")
	if code != 0 {
		t.Fatal(out)
	}
	var st climcp.ConfigState
	if err := json.Unmarshal([]byte(out), &st); err != nil {
		t.Fatal(err)
	}
	return st
}

func apply(t *testing.T, a *Adapter, st climcp.ConfigState) (climcp.ConfigApplyResult, int, string) {
	t.Helper()
	b, _ := json.Marshal(st)
	code, out := run(t, a, string(b), "apply")
	var res climcp.ConfigApplyResult
	if code == 0 {
		if err := json.Unmarshal([]byte(out), &res); err != nil {
			t.Fatal(err)
		}
	}
	return res, code, out
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSchemaAndGet(t *testing.T) {
	a, _ := setup(t, rulesFixture, configFixture)
	code, out := run(t, a, "", "schema")
	if code != 0 || strings.Contains(out, `"key":"detect_env"`) || !strings.Contains(out, "agent_delete_requires_tty") {
		t.Fatalf("schema: %d %s", code, out)
	}
	if !strings.Contains(out, `"profiles":false`) || !strings.Contains(out, `"ai_writable":false`) {
		t.Fatalf("schema: %s", out)
	}
	st := get(t, a)
	if len(st.Profiles) != 1 || st.Profiles[0].Name != "default" {
		t.Fatalf("profiles: %+v", st.Profiles)
	}
	v := st.Profiles[0].Values
	if v["stale_enabled"] != "true" || v["stale_older_than"] != "180d" || v["clean_exclude"] != `["keep*"]` {
		t.Fatalf("values: %v", v)
	}
	if v["agent_delete_requires_tty"] != "true" || strings.Contains(strings.Join(mapVals(v), ","), "CLAUDECODE") {
		t.Fatalf("agent values: %v", v)
	}
	rows := st.Lists["rules"]
	if len(rows) != 2 || rows[0].ID != "mine" || rows[0].Values["paths"] != `["~/tmp/mine"]` || rows[1].Values["disabled"] != "true" {
		t.Fatalf("rows: %+v", rows)
	}
	_, exp := run(t, a, "", "export")
	_, g := run(t, a, "", "get")
	if exp != g {
		t.Fatalf("export != get")
	}
}

func mapVals(m map[string]string) []string {
	var o []string
	for _, v := range m {
		o = append(o, v)
	}
	return o
}

func TestEmptyIsEmptyState(t *testing.T) {
	a, _ := setup(t, "", "")
	st := get(t, a)
	if len(st.Profiles) != 0 || len(st.Lists["rules"]) != 0 {
		t.Fatalf("%+v", st)
	}
}

func TestIdempotent(t *testing.T) {
	a, dir := setup(t, rulesFixture, configFixture)
	beforeR, beforeC := read(t, dir, rulesFile), read(t, dir, configFile)
	res, code, out := apply(t, a, get(t, a))
	if code != 0 || len(res.Changed) != 0 || res.Backup != "" {
		t.Fatalf("%d %+v %s", code, res, out)
	}
	if read(t, dir, rulesFile) != beforeR || read(t, dir, configFile) != beforeC {
		t.Fatal("files changed")
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "backup-*")); len(m) != 0 {
		t.Fatalf("backup: %v", m)
	}
}

func TestRulesAddEditRemoveRename(t *testing.T) {
	a, dir := setup(t, rulesFixture, configFixture)
	st := get(t, a)
	// edit mine, keep the 2nd row untouched, add one, then rename the 2nd (= delete + add)
	st.Lists["rules"][0].Values["reason"] = "바뀐 이유"
	st.Lists["rules"][0].Values["name"] = "" // "" removes the key
	st.Lists["rules"] = append(st.Lists["rules"], climcp.ConfigRow{ID: "new-one", Values: map[string]string{
		"group": "review", "action": "command", "command": `["go","clean"]`, "paths": `["~/n"]`, "reason": "신규",
	}})
	res, code, out := apply(t, a, st)
	if code != 0 {
		t.Fatalf("%s", out)
	}
	if strings.Join(res.Changed, ",") != "rules.mine,rules.new-one" {
		t.Fatalf("changed: %v", res.Changed)
	}
	if !strings.HasPrefix(res.Backup, filepath.Join(dir, "backup-")) {
		t.Fatalf("backup: %q", res.Backup)
	}
	if got := read(t, res.Backup, rulesFile); got != rulesFixture {
		t.Fatalf("backup content differs")
	}
	if _, err := os.Stat(filepath.Join(res.Backup, configFile)); err == nil {
		t.Fatal("config.yaml backed up though unchanged")
	}
	rules := read(t, dir, rulesFile)
	for _, want := range []string{"# my rules", "바뀐 이유", "id: new-one", "id: go-build-cache", "disabled: true"} {
		if !strings.Contains(rules, want) {
			t.Errorf("missing %q in\n%s", want, rules)
		}
	}
	if strings.Contains(rules, "keep this comment") || strings.Contains(rules, "name: 내 규칙") {
		t.Errorf("name should be removed:\n%s", rules)
	}
	if read(t, dir, configFile) != configFixture {
		t.Fatal("config.yaml touched")
	}

	// second identical apply: nothing
	res, code, _ = apply(t, a, get(t, a))
	if code != 0 || len(res.Changed) != 0 || res.Backup != "" {
		t.Fatalf("second: %+v", res)
	}

	// rename go-build-cache (disable builtin) -> delete + add
	st = get(t, a)
	for i, r := range st.Lists["rules"] {
		if r.ID == "go-build-cache" {
			st.Lists["rules"][i].ID = "go-build-cache2"
		}
	}
	res, code, out = apply(t, a, st)
	if code != 0 || strings.Join(res.Changed, ",") != "rules.go-build-cache,rules.go-build-cache2" {
		t.Fatalf("%d %+v %s", code, res, out)
	}
	// remove all
	st = get(t, a)
	st.Lists["rules"] = nil
	res, code, out = apply(t, a, st)
	if code != 0 || len(res.Changed) != 3 {
		t.Fatalf("%d %+v %s", code, res, out)
	}
	if st := get(t, a); len(st.Lists["rules"]) != 0 {
		t.Fatalf("rows left: %+v", st.Lists["rules"])
	}
}

func TestDisableBuiltin(t *testing.T) {
	a, dir := setup(t, "", "")
	st := climcp.ConfigState{Lists: map[string][]climcp.ConfigRow{"rules": {{ID: "npm-cache", Values: map[string]string{
		"group": "safe", "action": "contents", "reason": "r", "paths": `["~/.npm"]`, "disabled": "true"}}}}}
	res, code, out := apply(t, a, st)
	if code != 0 || res.Backup != "" || len(res.Changed) != 1 {
		t.Fatalf("%d %+v %s", code, res, out)
	}
	if !strings.Contains(read(t, dir, rulesFile), "disabled: true") {
		t.Fatal(read(t, dir, rulesFile))
	}
	if fi, _ := os.Stat(filepath.Join(dir, rulesFile)); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", fi.Mode())
	}
}

func TestSettingsChangeKeepsAgentAndComments(t *testing.T) {
	a, dir := setup(t, rulesFixture, configFixture)
	st := get(t, a)
	v := st.Profiles[0].Values
	v["stale_paths"] = `["/Volumes/Develop/archive"]`
	v["stale_min_size"] = "1GB"
	v["clean_exclude"] = `["keep*","x/y"]`
	v["stale_older_than"] = "" // remove
	res, code, out := apply(t, a, st)
	if code != 0 {
		t.Fatal(out)
	}
	if strings.Join(res.Changed, ",") != "default.clean_exclude,default.stale_min_size,default.stale_older_than,default.stale_paths" {
		t.Fatalf("changed %v", res.Changed)
	}
	got := read(t, dir, configFile)
	for _, want := range []string{"# settings", "detect_env: [CLAUDECODE]", "# guard", "delete_requires_tty: true", "min_size: 1GB", "/Volumes/Develop/archive", "x/y"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "older_than") {
		t.Errorf("older_than not removed:\n%s", got)
	}
	if read(t, res.Backup, configFile) != configFixture {
		t.Fatal("backup differs")
	}
	if read(t, dir, rulesFile) != rulesFixture {
		t.Fatal("rules.yaml touched")
	}
	// the TTY guard is writable; detect_env stays
	st = get(t, a)
	st.Profiles[0].Values["agent_delete_requires_tty"] = "false"
	if res, code, out := apply(t, a, st); code != 0 || strings.Join(res.Changed, ",") != "default.agent_delete_requires_tty" {
		t.Fatalf("%d %+v %s", code, res, out)
	}
	if g := read(t, dir, configFile); !strings.Contains(g, "delete_requires_tty: false") || !strings.Contains(g, "detect_env: [CLAUDECODE]") {
		t.Errorf("guard:\n%s", g)
	}
	// removing every stale key drops the empty parent
	st = get(t, a)
	for _, k := range []string{"stale_enabled", "stale_paths", "stale_min_size"} {
		st.Profiles[0].Values[k] = ""
	}
	if _, code, out := apply(t, a, st); code != 0 {
		t.Fatal(out)
	}
	if strings.Contains(read(t, dir, configFile), "stale:") {
		t.Errorf("empty stale: left:\n%s", read(t, dir, configFile))
	}
}

func TestSettingFormatErrors(t *testing.T) {
	a, dir := setup(t, "", configFixture)
	for k, v := range map[string]string{
		"stale_older_than": "6 months", "stale_min_size": "big", "stale_paths": "~/x",
		"stale_enabled": "yes", "agent": "x",
	} {
		_, code, out := apply(t, a, climcp.ConfigState{Profiles: []climcp.ConfigProfile{{Name: "default", Default: true, Values: map[string]string{k: v}}}})
		if code != 1 || !strings.Contains(out, `"invalid"`) {
			t.Errorf("%s=%s: %d %s", k, v, code, out)
		}
	}
	if read(t, dir, configFile) != configFixture {
		t.Fatal("file changed")
	}
}

func TestDiskmanWarningBlocksWrite(t *testing.T) {
	a, dir := setup(t, rulesFixture, configFixture)
	st := get(t, a)
	st.Lists["rules"][0].Values["group"] = "BAD" // not a choice -> refused by us first
	if _, code, _ := apply(t, a, st); code != 1 {
		t.Fatal("choice check should refuse")
	}
	st = get(t, a)
	st.Lists["rules"][0].Values["reason"] = "BAD"
	_, code, out := apply(t, a, st)
	if code != 1 || !strings.Contains(out, `"invalid"`) || !strings.Contains(out, "invalid group BAD") {
		t.Fatalf("%d %s", code, out)
	}
	if read(t, dir, rulesFile) != rulesFixture || read(t, dir, configFile) != configFixture {
		t.Fatal("files changed")
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "backup-*")); len(m) != 0 {
		t.Fatalf("backup: %v", m)
	}
}

func TestMissingDiskmanRefusesWrite(t *testing.T) {
	a, dir := setup(t, rulesFixture, "")
	a.Bin = ""
	st := get(t, a)
	st.Lists["rules"][0].Values["reason"] = "z"
	_, code, _ := apply(t, a, st)
	if code != 1 || read(t, dir, rulesFile) != rulesFixture {
		t.Fatalf("code %d", code)
	}
}

func TestUnknownFieldAndList(t *testing.T) {
	a, _ := setup(t, "", "")
	for _, st := range []climcp.ConfigState{
		{Lists: map[string][]climcp.ConfigRow{"rules": {{ID: "a", Values: map[string]string{"bogus": "1"}}}}},
		{Lists: map[string][]climcp.ConfigRow{"other": {}}},
		{Lists: map[string][]climcp.ConfigRow{"rules": {{ID: "a", Values: map[string]string{}}, {ID: "a", Values: map[string]string{}}}}},
		{Profiles: []climcp.ConfigProfile{{Name: "x", Values: map[string]string{}}}},
	} {
		if _, code, out := apply(t, a, st); code != 1 {
			t.Errorf("want refusal: %d %s", code, out)
		}
	}
}

func TestVerify(t *testing.T) {
	a, _ := setup(t, rulesFixture, configFixture)
	code, out := run(t, a, "", "verify")
	var res climcp.ConfigVerifyResult
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || !res.OK {
		t.Fatalf("%d %s", code, out)
	}
	if res.Detail["builtin"] != float64(2) || res.Detail["user"] != float64(1) {
		t.Fatalf("detail %v", res.Detail)
	}
	// warnings -> ok:false, exit 0
	bad, _ := setup(t, "- id: a\n  reason: BAD\n", "")
	code, out = run(t, bad, "", "verify")
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.OK {
		t.Fatalf("%d %s", code, out)
	}
	// no binary -> ok:false, exit 0
	nb, _ := setup(t, "", "")
	nb.Bin = ""
	code, out = run(t, nb, "", "verify")
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.OK {
		t.Fatalf("%d %s", code, out)
	}
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""))
}
