// @author Seok Kyun. Choi.
// @since 2026-12-10
package climcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func rootConfig(path string) *YAMLConfig {
	return &YAMLConfig{
		Layout: LayoutRoot,
		Path:   path,
		Fields: []YAMLField{
			{ConfigField: ConfigField{Key: "token", Kind: "secret", Required: true}},
			{ConfigField: ConfigField{Key: "country", Kind: "text"}},
			{ConfigField: ConfigField{Key: "timeout", Kind: "text"}, Int: true},
		},
	}
}

func TestLayoutRootReadsAndWritesAtTheDocumentRoot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	// A `default:` section is not where this layout keeps its fields: it stays untouched.
	raw := "# keep\ntoken: T1\ncountry: KR\ndefault:\n  token: NOT-OURS\n"
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	y := rootConfig(path)

	if y.Schema().Profiles {
		t.Error("LayoutRoot에는 프로필이 없다")
	}
	st, err := y.Read(true)
	if err != nil || len(st.Profiles) != 1 {
		t.Fatalf("Read: %v %+v", err, st)
	}
	p := st.Profiles[0]
	if p.Name != "default" || !p.Default || p.Secrets["token"] != "T1" || p.Values["country"] != "KR" {
		t.Fatalf("profile = %+v", p)
	}

	p.Secrets["token"] = "T2"
	p.Values["country"] = ""
	p.Values["timeout"] = "45"
	st.Profiles[0] = p
	res, err := y.Apply(st)
	if err != nil || len(res.Changed) == 0 || res.Backup == "" {
		t.Fatalf("Apply: %v %+v", err, res)
	}
	out, _ := os.ReadFile(path)
	text := string(out)
	for _, want := range []string{"# keep", "token: T2", "timeout: 45", "token: NOT-OURS"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q가 없다:\n%s", want, text)
		}
	}
	if strings.Contains(text, "country:") {
		t.Errorf("빈 값으로 지운 country가 남았다:\n%s", text)
	}

	again, err := y.Apply(st)
	if err != nil || len(again.Changed) != 0 || again.Backup != "" {
		t.Errorf("같은 상태를 다시 넣으면 변화가 없어야 한다: %v %+v", err, again)
	}
}

func TestLayoutRootRefusesSeveralProfiles(t *testing.T) {
	y := rootConfig(filepath.Join(t.TempDir(), "config.yaml"))
	st := ConfigState{Profiles: []ConfigProfile{
		{Name: "a", Secrets: map[string]string{"token": "x"}},
		{Name: "b", Secrets: map[string]string{"token": "y"}},
	}}
	if _, err := y.Apply(st); err == nil {
		t.Fatal("프로필 둘이 받아들여졌다")
	}
}

func TestLayoutRootRenderHasNoDefaultSection(t *testing.T) {
	y := rootConfig("")
	out, err := y.Render(ConfigState{Profiles: []ConfigProfile{{Name: "default", Default: true, Secrets: map[string]string{"token": "T"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(out); got != "token: T\n" {
		t.Errorf("Render = %q", got)
	}
}
