// @author Seok Kyun. Choi.
// @since 2026-11-05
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

const fixture = `{
  "environments": ["dev", "prod"],
  "extra": {"keep": true},
  "tunnels": [
    {"env": "dev", "name": "db", "command": "ssh", "args": ["-N", "-L", "15432:db:5432", "bastion"], "note": "keep-me"},
    {"name": "web", "command": "ssh", "args": ["-N", "web"]}
  ],
  "hosts": [
    {"env": "prod", "name": "app", "hostname": "10.0.0.5", "user": "deploy", "port": "22", "proxy_jump": "bastion"}
  ]
}`

func newAdapter(t *testing.T, content string) (*Adapter, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if content != "" {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Date(2026, 11, 5, 9, 0, 0, 0, time.UTC)
	return &Adapter{Path: path, Now: func() time.Time { at = at.Add(time.Second); return at }}, path
}

func run(t *testing.T, a *Adapter, stdin string, args ...string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := climcp.RunConfig(context.Background(), a, args, strings.NewReader(stdin), &out)
	return code, out.String()
}

func state(t *testing.T, a *Adapter) climcp.ConfigState {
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

func apply(t *testing.T, a *Adapter, st climcp.ConfigState) climcp.ConfigApplyResult {
	t.Helper()
	b, _ := json.Marshal(st)
	code, out := run(t, a, string(b), "apply")
	if code != 0 {
		t.Fatalf("apply: %s", out)
	}
	var res climcp.ConfigApplyResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	return res
}

func TestSchema(t *testing.T) {
	a, _ := newAdapter(t, "")
	code, out := run(t, a, "", "schema")
	if code != 0 {
		t.Fatal(out)
	}
	var s climcp.ConfigSchema
	json.Unmarshal([]byte(out), &s)
	if s.Standard != 1 || s.Profiles || len(s.Fields) != 0 || len(s.Lists) != 2 {
		t.Fatalf("schema %+v", s)
	}
	for _, l := range s.Lists {
		if l.AIWritable {
			t.Errorf("%s ai_writable", l.Key)
		}
		for _, f := range l.Fields {
			if f.Kind == "secret" {
				t.Errorf("secret field %s", f.Key)
			}
			if f.Multi != (l.Key == listTunnels && f.Key == "args") {
				t.Errorf("%s.%s multi=%v", l.Key, f.Key, f.Multi)
			}
		}
	}
}

func TestGet(t *testing.T) {
	a, _ := newAdapter(t, fixture)
	st := state(t, a)
	tun := st.Lists["tunnels"]
	if len(tun) != 2 || tun[0].ID != "dev/db" || tun[1].ID != "web" {
		t.Fatalf("tunnels %+v", tun)
	}
	if tun[0].Values["args"] != `["-N","-L","15432:db:5432","bastion"]` {
		t.Errorf("args %q", tun[0].Values["args"])
	}
	if st.Lists["hosts"][0].Values["proxy_jump"] != "bastion" || len(st.Profiles) != 0 {
		t.Errorf("hosts %+v", st)
	}
}

func TestGetMissingFile(t *testing.T) {
	a, path := newAdapter(t, "")
	st := state(t, a)
	if len(st.Lists["tunnels"]) != 0 {
		t.Fatal(st)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("get must not create the file")
	}
}

func TestApplyIdempotent(t *testing.T) {
	a, path := newAdapter(t, fixture)
	before, _ := os.ReadFile(path)
	res := apply(t, a, state(t, a))
	if len(res.Changed) != 0 || res.Backup != "" {
		t.Fatalf("res %+v", res)
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Fatal("file rewritten")
	}
}

func TestApplyAddEditRenameDelete(t *testing.T) {
	a, path := newAdapter(t, fixture)
	st := state(t, a)
	// edit: omitted keys are kept, "" removes
	st.Lists["tunnels"][0].Values = map[string]string{"command": "autossh"}
	// rename: new id web -> web2 (delete + add)
	st.Lists["tunnels"][1] = climcp.ConfigRow{ID: "web2", Values: map[string]string{"name": "web2", "command": "ssh", "args": `["-N","web2"]`}}
	// add host, delete none
	st.Lists["hosts"] = append(st.Lists["hosts"], climcp.ConfigRow{ID: "new", Values: map[string]string{"name": "new", "hostname": "h", "user": "u", "port": "22"}})
	res := apply(t, a, st)
	if res.Backup == "" || len(res.Changed) != 4 {
		t.Fatalf("res %+v", res)
	}
	raw, _ := os.ReadFile(path)
	s := string(raw)
	for _, want := range []string{`"extra"`, `"environments"`, `"note": "keep-me"`, `"autossh"`, `"web2"`} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s in %s", want, s)
		}
	}
	if strings.Contains(s, `"name": "web"`) {
		t.Error("old row kept")
	}
	if res := apply(t, a, state(t, a)); len(res.Changed) != 0 {
		t.Errorf("second apply changed %v", res.Changed)
	}
	st = state(t, a)
	st.Lists["tunnels"] = st.Lists["tunnels"][:1]
	apply(t, a, st)
	if got := state(t, a).Lists["tunnels"]; len(got) != 1 {
		t.Fatalf("after delete %+v", got)
	}
	// untouched list stays when the state omits it
	if got := state(t, a).Lists["hosts"]; len(got) != 2 {
		t.Fatalf("hosts %+v", got)
	}
}

func TestApplyCreatesFile(t *testing.T) {
	a, path := newAdapter(t, "")
	res := apply(t, a, climcp.ConfigState{Lists: map[string][]climcp.ConfigRow{"tunnels": {{ID: "t", Values: map[string]string{"name": "t", "command": "ssh", "args": `["-N"]`}}}}})
	if res.Backup != "" || len(res.Changed) != 1 {
		t.Fatalf("res %+v", res)
	}
	fi, err := os.Stat(path)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("stat %v %v", fi, err)
	}
}

func TestApplyRejects(t *testing.T) {
	a, path := newAdapter(t, fixture)
	before, _ := os.ReadFile(path)
	bad := []string{
		`{"lists":{"tunnels":[{"id":"x","values":{"name":"x"}}]}}`,
		`{"lists":{"tunnels":[{"id":"x","values":{"name":"x","command":"ssh","args":"notjson"}}]}}`,
		`{"lists":{"tunnels":[{"id":"x","values":{"name":"x","command":"ssh","args":"[]","bogus":"1"}}]}}`,
		`{"lists":{"tunnels":[{"id":"x","values":{"name":"x","command":"ssh","args":"[]"},"secrets":{"password":"p"}}]}}`,
		`{"lists":{"tunnels":[{"id":"a","values":{"name":"a","command":"ssh","args":"[]"}},{"id":"b","values":{"name":"a","command":"ssh","args":"[]"}}]}}`,
		`{"lists":{"nope":[]}}`,
		`{"profiles":[{"name":"p","default":true,"values":{}}]}`,
	}
	for _, in := range bad {
		if code, out := run(t, a, in, "apply"); code == 0 {
			t.Errorf("accepted %s -> %s", in, out)
		}
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Fatal("file changed on rejected apply")
	}
}

func TestVerify(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "sshman")
	os.WriteFile(fake, []byte("#!/bin/sh\necho '{\"ok\":true,\"data\":[{\"name\":\"a\"},{\"name\":\"b\"}]}'\n"), 0o755)
	a, _ := newAdapter(t, "")
	a.Bin = fake
	code, out := run(t, a, "", "verify")
	if code != 0 || !strings.Contains(out, `"ok":true`) || !strings.Contains(out, `"tunnels":2`) {
		t.Fatalf("%d %s", code, out)
	}
	a.Bin = filepath.Join(dir, "missing")
	code, out = run(t, a, "", "verify")
	if code != 0 || !strings.Contains(out, `"ok":false`) {
		t.Fatalf("%d %s", code, out)
	}
	if code, _ := run(t, a, "", "verify", "--profile", "x"); code == 0 {
		t.Error("profile accepted")
	}
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""))
}
