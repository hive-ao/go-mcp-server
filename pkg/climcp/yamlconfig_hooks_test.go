// @author Seok Kyun. Choi.
// @since 2026-12-22
package climcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestYAMLHooks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "default:\n  profile: acme\n  marked: yes\nprofiles:\n  work:\n    host: w\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	var finished []string
	y := &YAMLConfig{
		Layout: LayoutDefaultFallback, DefaultKey: "profile", AliasDefault: true, Path: path,
		Fields: []YAMLField{
			{ConfigField: ConfigField{Key: "host", Kind: "text"}},
			{ConfigField: ConfigField{Key: "tenant", Kind: "text"}},
		},
		Declared: func(_, e *yaml.Node) bool { return YAMLScalarOf(e, "marked") != "" },
		Fill:     func(_, _ *yaml.Node, v map[string]string) { v["tenant"] = "shared" },
		Finish: func(_, _ *yaml.Node, _ bool, old, now map[string]string) {
			switch {
			case old == nil:
				finished = append(finished, "new")
			case now == nil:
				finished = append(finished, "removed")
			default:
				finished = append(finished, "kept")
			}
		},
	}

	st, err := y.Read(false)
	if err != nil || len(st.Profiles) != 2 || st.Profiles[0].Name != "default" || !st.Profiles[0].Default || st.Profiles[1].Values["tenant"] != "shared" {
		t.Fatalf("read = %+v %v", st, err)
	}
	if res, err := y.Apply(st); err != nil || len(res.Changed) != 0 || len(finished) != 0 {
		t.Fatalf("an unchanged state writes nothing: %+v %v %v", res, err, finished)
	}

	// Removing "default" and adding a profile reaches the hook for both.
	st.Profiles = []ConfigProfile{st.Profiles[1], {Name: "new", Values: map[string]string{"host": "n"}}}
	if _, err := y.Apply(st); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(finished, ","); got != "removed,kept,new" {
		t.Errorf("finished = %s", got)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "tenant") {
		t.Errorf("a filled value that did not change is not written:\n%s", raw)
	}
}
