// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package configtest runs the `config` contract checks against a service's
// ConfigAdapter. A service test supplies a sample file and a new profile and
// calls Run.
package configtest

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// CheckAuth returns what is wrong with the auth of a schema: an unknown method,
// two methods that cannot be told apart, a field that is not in the schema or a
// filled field that is not a secret.
func CheckAuth(s climcp.ConfigSchema) []string {
	kinds := map[string]string{}
	for _, f := range s.Fields {
		kinds[f.Key] = f.Kind
	}
	var bad []string
	seen := map[string]bool{}
	for _, a := range s.Auth {
		name := a.Method + "/" + a.ID
		if a.Method != climcp.AuthLogin && a.Method != climcp.AuthKey {
			bad = append(bad, "알 수 없는 method: "+a.Method)
		}
		if seen[name] {
			bad = append(bad, "같은 method·id가 둘이다: "+name)
		}
		seen[name] = true
		for _, k := range a.Fields {
			if kinds[k] == "" {
				bad = append(bad, name+": 스키마에 없는 fields 칸 "+k)
			}
		}
		for _, k := range a.Fills {
			if kinds[k] != "secret" {
				bad = append(bad, name+": fills는 스키마의 비밀 칸이어야 한다: "+k)
			}
		}
	}
	return bad
}

// Auth runs `config schema` on a and checks that "auth" is a valid array equal
// to want.
func Auth(t *testing.T, a climcp.ConfigAdapter, want ...climcp.ConfigAuth) {
	t.Helper()
	code, out := call(t, a, "", "schema")
	var s climcp.ConfigSchema
	if code != 0 || json.Unmarshal([]byte(out), &s) != nil {
		t.Fatalf("config schema: code=%d %s", code, out)
	}
	if s.Auth == nil {
		t.Fatalf("auth는 배열이어야 한다: %s", out)
	}
	for _, b := range CheckAuth(s) {
		t.Error(b)
	}
	if want == nil {
		want = []climcp.ConfigAuth{}
	}
	got, _ := json.Marshal(s.Auth)
	exp, _ := json.Marshal(want)
	if string(got) != string(exp) {
		t.Errorf("auth = %s, want %s", got, exp)
	}
}

// Case describes one service.
type Case struct {
	// New builds the adapter for a config file path.
	New func(path string) climcp.ConfigAdapter
	// Sample is a config file with a comment, a key outside the schema and
	// every secret filled in.
	Sample string
	// Secrets are the secret values in Sample; none may appear in `get`.
	Secrets []string
	// Comment and Unknown must still be in the file after an apply.
	Comment string
	Unknown string
	// Change edits the first profile of the exported state (any field).
	Change func(p *climcp.ConfigProfile)
	// NewProfile is added by an apply; it is valid and complete. Nil for
	// configurations without profiles.
	NewProfile *climcp.ConfigProfile
	// Bad turns a copy of NewProfile into one the adapter must refuse (a
	// required secret or value removed). Nil skips the check.
	Bad func(p *climcp.ConfigProfile)
	// NewBin builds an adapter that runs the original CLI bin on the given
	// config path; VerifyCmd is the space-separated command it must run.
	NewBin    func(bin, path string) climcp.ConfigAdapter
	VerifyCmd string
	// Flat is true for a configuration without profiles.
	Flat bool
}

func call(t *testing.T, a climcp.ConfigAdapter, stdin string, args ...string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := climcp.RunConfig(context.Background(), a, args, strings.NewReader(stdin), &out)
	return code, out.String()
}

func state(t *testing.T, a climcp.ConfigAdapter, sub string) climcp.ConfigState {
	t.Helper()
	code, out := call(t, a, "", sub)
	if code != 0 {
		t.Fatalf("config %s: code=%d %s", sub, code, out)
	}
	var st climcp.ConfigState
	if err := json.Unmarshal([]byte(out), &st); err != nil {
		t.Fatalf("config %s 출력이 JSON이 아니다: %v\n%s", sub, err, out)
	}
	return st
}

func apply(t *testing.T, a climcp.ConfigAdapter, st climcp.ConfigState) (climcp.ConfigApplyResult, int, string) {
	t.Helper()
	b, _ := json.Marshal(st)
	code, out := call(t, a, string(b), "apply")
	var res climcp.ConfigApplyResult
	if code == 0 {
		if err := json.Unmarshal([]byte(out), &res); err != nil {
			t.Fatalf("apply 출력이 JSON이 아니다: %v\n%s", err, out)
		}
	}
	return res, code, out
}

func countBackups(t *testing.T, path string) int {
	t.Helper()
	m, _ := filepath.Glob(path + ".bak-*")
	return len(m)
}

// Run executes the contract checks.
func Run(t *testing.T, c Case) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(c.Sample), 0o600); err != nil {
		t.Fatal(err)
	}
	a := c.New(path)

	t.Run("schema", func(t *testing.T) {
		code, out := call(t, a, "", "schema")
		var s climcp.ConfigSchema
		if code != 0 || json.Unmarshal([]byte(out), &s) != nil {
			t.Fatalf("code=%d %s", code, out)
		}
		if s.Standard != 1 || len(s.Fields) == 0 {
			t.Fatalf("schema = %+v", s)
		}
		for _, b := range CheckAuth(s) {
			t.Error(b)
		}
		if s.Auth == nil {
			t.Errorf("auth는 배열이어야 한다: %s", out)
		}
		if !strings.Contains(out, `"lists":[]`) {
			t.Errorf("lists는 빈 배열이어야 한다: %s", out)
		}
	})

	t.Run("get에 비밀이 없고 export에 있다", func(t *testing.T) {
		_, out := call(t, a, "", "get")
		for _, s := range c.Secrets {
			if strings.Contains(out, s) {
				t.Errorf("get 출력에 비밀 %q가 있다", s)
			}
		}
		st := state(t, a, "get")
		if len(c.Secrets) > 0 && (len(st.Profiles) == 0 || len(st.Profiles[0].SecretsSet) == 0) {
			t.Fatalf("secrets_set이 비었다: %+v", st)
		}
		_, exp := call(t, a, "", "export")
		for _, s := range c.Secrets {
			if !strings.Contains(exp, s) {
				t.Errorf("export 출력에 비밀 %q가 없다", s)
			}
		}
	})

	t.Run("멱등 — 내보낸 상태를 그대로 넣으면 아무것도 안 쓴다", func(t *testing.T) {
		before, _ := os.ReadFile(path)
		res, code, out := apply(t, a, state(t, a, "export"))
		if code != 0 || len(res.Changed) != 0 || res.Backup != "" {
			t.Fatalf("code=%d res=%+v %s", code, res, out)
		}
		// get 모양(비밀 없음)을 넣어도 기존 비밀을 유지해 그대로다.
		res, code, out = apply(t, a, state(t, a, "get"))
		if code != 0 || len(res.Changed) != 0 || res.Backup != "" {
			t.Fatalf("get 모양: code=%d res=%+v %s", code, res, out)
		}
		after, _ := os.ReadFile(path)
		if !bytes.Equal(before, after) || countBackups(t, path) != 0 {
			t.Errorf("파일이 바뀌었거나 백업이 생겼다")
		}
	})

	t.Run("값을 바꾸면 백업 후 쓰고 스키마 밖 키·주석을 보존하며 두 번째는 변화 없음", func(t *testing.T) {
		st := state(t, a, "export")
		c.Change(&st.Profiles[0])
		res, code, out := apply(t, a, st)
		if code != 0 || len(res.Changed) == 0 || res.Backup == "" {
			t.Fatalf("code=%d res=%+v %s", code, res, out)
		}
		for _, ch := range res.Changed {
			for _, s := range c.Secrets {
				if strings.Contains(ch, s) {
					t.Errorf("changed에 비밀 값이 있다: %q", ch)
				}
			}
		}
		if _, err := os.Stat(res.Backup); err != nil {
			t.Errorf("백업이 없다: %v", err)
		}
		raw, _ := os.ReadFile(path)
		if !strings.Contains(string(raw), c.Unknown) {
			t.Errorf("스키마 밖 키 %q가 사라졌다:\n%s", c.Unknown, raw)
		}
		if !strings.Contains(string(raw), c.Comment) {
			t.Errorf("주석 %q가 사라졌다:\n%s", c.Comment, raw)
		}
		backups := countBackups(t, path)
		res, code, out = apply(t, a, st)
		if code != 0 || len(res.Changed) != 0 || res.Backup != "" || countBackups(t, path) != backups {
			t.Errorf("두 번째 apply: code=%d res=%+v %s", code, res, out)
		}
	})

	if c.NewBin != nil {
		t.Run("verify", func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "cli")
			script := "#!/bin/sh\necho \"$@\" > \"$0.args\"\necho '{\"status\":\"success\",\"data\":{}}'\n"
			if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			va := c.NewBin(bin, path)
			args := []string{"verify"}
			want := "--config " + path + " "
			if !c.Flat {
				args = append(args, "--profile", "work")
				want += "--profile work "
			}
			want += c.VerifyCmd + " --agent --json"
			code, out := call(t, va, "", args...)
			var res climcp.ConfigVerifyResult
			if code != 0 || json.Unmarshal([]byte(out), &res) != nil || !res.OK {
				t.Fatalf("code=%d %s", code, out)
			}
			got, _ := os.ReadFile(bin + ".args")
			if strings.TrimSpace(string(got)) != want {
				t.Errorf("args = %q, want %q", strings.TrimSpace(string(got)), want)
			}

			fail := filepath.Join(t.TempDir(), "cli")
			os.WriteFile(fail, []byte("#!/bin/sh\necho '{\"status\":\"error\",\"error\":{\"code\":\"auth\",\"message\":\"401\"}}'\nexit 1\n"), 0o755)
			code, out = call(t, c.NewBin(fail, path), "", "verify")
			if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.OK || !strings.Contains(res.Message, "401") {
				t.Errorf("연결 실패는 ok:false·종료 코드 0: code=%d %s", code, out)
			}
		})
	}

	if c.NewProfile == nil {
		return
	}

	t.Run("프로필 추가·삭제", func(t *testing.T) {
		st := state(t, a, "export")
		nameCount := len(st.Profiles)
		// 필수 비밀이 없는 새 프로필은 아무것도 쓰지 않고 오류.
		if c.Bad != nil {
			bad := *c.NewProfile
			bad.Values = map[string]string{}
			for k, v := range c.NewProfile.Values {
				bad.Values[k] = v
			}
			bad.Secrets = map[string]string{}
			for k, v := range c.NewProfile.Secrets {
				bad.Secrets[k] = v
			}
			c.Bad(&bad)
			bst := st
			bst.Profiles = append(append([]climcp.ConfigProfile{}, st.Profiles...), bad)
			before, _ := os.ReadFile(path)
			if _, code, _ := apply(t, a, bst); code == 0 {
				t.Fatalf("필수 값이 빠진 새 프로필이 받아들여졌다")
			}
			if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
				t.Errorf("오류인데 파일이 바뀌었다")
			}
		}

		gst := st
		gst.Profiles = append(append([]climcp.ConfigProfile{}, st.Profiles...), *c.NewProfile)
		res, code, out := apply(t, a, gst)
		if code != 0 || len(res.Changed) == 0 {
			t.Fatalf("추가: code=%d res=%+v %s", code, res, out)
		}
		got := state(t, a, "get")
		if len(got.Profiles) != nameCount+1 {
			t.Fatalf("프로필 수 %d, 기대 %d", len(got.Profiles), nameCount+1)
		}

		// 새 프로필을 지운다.
		dst := state(t, a, "export")
		kept := []climcp.ConfigProfile{}
		for _, p := range dst.Profiles {
			if p.Name != c.NewProfile.Name {
				kept = append(kept, p)
			}
		}
		dst.Profiles = kept
		res, code, out = apply(t, a, dst)
		if code != 0 || len(res.Changed) == 0 {
			t.Fatalf("삭제: code=%d res=%+v %s", code, res, out)
		}
		if got := state(t, a, "get"); len(got.Profiles) != nameCount {
			t.Errorf("삭제 뒤 프로필 수 %d, 기대 %d", len(got.Profiles), nameCount)
		}
		raw, _ := os.ReadFile(path)
		if !strings.Contains(string(raw), c.Unknown) {
			t.Errorf("삭제 뒤 스키마 밖 키가 사라졌다")
		}
	})

	t.Run("새 파일은 권한 600", func(t *testing.T) {
		np := filepath.Join(t.TempDir(), "sub", "config.yaml")
		na := c.New(np)
		st := climcp.ConfigState{Profiles: []climcp.ConfigProfile{*c.NewProfile}}
		st.Profiles[0].Default = true
		if _, code, out := apply(t, na, st); code != 0 {
			t.Fatalf("code=%d %s", code, out)
		}
		fi, err := os.Stat(np)
		if err != nil || fi.Mode().Perm() != 0o600 {
			t.Errorf("stat=%v err=%v", fi, err)
		}
	})
}
