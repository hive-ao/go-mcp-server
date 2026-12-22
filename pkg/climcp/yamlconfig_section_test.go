// @author Seok Kyun. Choi.
// @since 2026-12-22
package climcp

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// sectionConfig has a field kept in its own mapping (token) and one whose place
// differs between the top of the file and a named profile (scope).
func sectionConfig(layout YAMLLayout, path string) *YAMLConfig {
	return &YAMLConfig{
		Layout: layout,
		Path:   path,
		Fields: []YAMLField{
			{ConfigField: ConfigField{Key: "client_id", Kind: "text"}},
			{ConfigField: ConfigField{Key: "token", Kind: "secret"}, Section: "auth", ProfileSection: "auth"},
			{ConfigField: ConfigField{Key: "scope", Kind: "text"}, YAMLKey: "gmail", Section: "default.scopes", ProfileSection: "granted.scopes"},
		},
	}
}

const sectionTop = `# keep-me
default:
  client_id: id-d
  scopes:
    gmail: s-d
auth:
  token: tk-d
  other: keep-top
profiles:
  work:
    client_id: id-w
    auth:
      token: tk-w
      other: keep-work # keep-line
    granted:
      scopes:
        gmail: s-w
`

const sectionProfilesOnly = `# keep-me
profiles:
  default:
    client_id: id-d
    auth:
      token: tk-d
      other: keep-top
    granted:
      scopes:
        gmail: s-d
  work:
    client_id: id-w
    auth:
      token: tk-w
      other: keep-work # keep-line
    granted:
      scopes:
        gmail: s-w
`

func sectionSetup(t *testing.T, layout YAMLLayout, content string) *YAMLConfig {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return sectionConfig(layout, path)
}

// sectionValues maps profile name to its token, scope and client_id.
func sectionValues(t *testing.T, y *YAMLConfig) map[string][3]string {
	t.Helper()
	st, err := y.Read(true)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][3]string{}
	for _, p := range st.Profiles {
		out[p.Name] = [3]string{p.Secrets["token"], p.Values["scope"], p.Values["client_id"]}
	}
	return out
}

func keptText(t *testing.T, y *YAMLConfig) {
	t.Helper()
	raw, err := os.ReadFile(y.Path)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"# keep-me", "# keep-line", "other: keep-top", "other: keep-work"} {
		if !strings.Contains(string(raw), s) {
			t.Errorf("lost %q:\n%s", s, raw)
		}
	}
}

func TestSectionFieldsPerProfile(t *testing.T) {
	cases := []struct {
		name    string
		layout  YAMLLayout
		content string
	}{
		{"default at the top", LayoutDefaultFallback, sectionTop},
		{"default section", LayoutDefaultSection, sectionTop},
		{"default under profiles", LayoutProfilesOnly, sectionProfilesOnly},
	}
	before := map[string][3]string{"default": {"tk-d", "s-d", "id-d"}, "work": {"tk-w", "s-w", "id-w"}}
	for _, c := range cases {
		for changed, other := range map[string]string{"default": "work", "work": "default"} {
			t.Run(c.name+"/change "+changed, func(t *testing.T) {
				y := sectionSetup(t, c.layout, c.content)
				if got := sectionValues(t, y); !reflect.DeepEqual(got, before) {
					t.Fatalf("read = %v", got)
				}
				st, err := y.Read(true)
				if err != nil {
					t.Fatal(err)
				}
				for i := range st.Profiles {
					if st.Profiles[i].Name == changed {
						st.Profiles[i].Secrets["token"] = "tk-new"
						st.Profiles[i].Values["scope"] = "s-new"
					}
				}
				if _, err := y.Apply(st); err != nil {
					t.Fatal(err)
				}
				got := sectionValues(t, y)
				if got[changed] != [3]string{"tk-new", "s-new", before[changed][2]} || got[other] != before[other] {
					t.Errorf("after apply = %v", got)
				}
				keptText(t, y)

				// Emptying a section field removes that profile's value only.
				for i := range st.Profiles {
					if st.Profiles[i].Name == changed {
						st.Profiles[i].Secrets["token"] = ""
						st.Profiles[i].Values["scope"] = ""
					}
				}
				if _, err := y.Apply(st); err != nil {
					t.Fatal(err)
				}
				got = sectionValues(t, y)
				if got[changed] != [3]string{"", "", before[changed][2]} || got[other] != before[other] {
					t.Errorf("after clear = %v", got)
				}
				keptText(t, y)
			})
		}

		for removed, kept := range map[string]string{"default": "work", "work": "default"} {
			t.Run(c.name+"/remove "+removed, func(t *testing.T) {
				y := sectionSetup(t, c.layout, c.content)
				st, err := y.Read(true)
				if err != nil {
					t.Fatal(err)
				}
				var rest []ConfigProfile
				for _, p := range st.Profiles {
					if p.Name == kept {
						rest = append(rest, p)
					}
				}
				st.Profiles = rest
				if _, err := y.Apply(st); err != nil {
					t.Fatal(err)
				}
				if got := sectionValues(t, y); !reflect.DeepEqual(got, map[string][3]string{kept: before[kept]}) {
					t.Errorf("after remove = %v", got)
				}
			})
		}
	}
}

// An empty ProfileSection puts the key directly in the profile.
func TestSectionFieldDirectlyInProfile(t *testing.T) {
	y := sectionSetup(t, LayoutDefaultFallback, "")
	y.Fields[1].ProfileSection = ""
	out, err := y.Render(ConfigState{Profiles: []ConfigProfile{
		{Name: "default", Default: true, Secrets: map[string]string{"token": "tk-d"}},
		{Name: "work", Secrets: map[string]string{"token": "tk-w"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Auth     map[string]string            `yaml:"auth"`
		Profiles map[string]map[string]string `yaml:"profiles"`
	}
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Auth["token"] != "tk-d" || doc.Profiles["work"]["token"] != "tk-w" {
		t.Errorf("render = %s", out)
	}
}
