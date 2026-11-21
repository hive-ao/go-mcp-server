// @author Seok Kyun. Choi.
// @since 2026-11-22
package climcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testYAMLConfig(path string) *YAMLConfig {
	return &YAMLConfig{
		HomeRel:    ".x-cli/config.yaml",
		Layout:     LayoutDefaultFallback,
		DefaultKey: "profile",
		Path:       path,
		Fields: []YAMLField{
			{ConfigField: ConfigField{Key: "host", Kind: "text", Required: true}},
			{ConfigField: ConfigField{Key: "token", Kind: "secret", Required: true}},
		},
	}
}

const runtimeState = `{"profiles":[
 {"name":"work","default":true,"values":{"host":"https://h"},"secrets":{"token":"SECRET-A"}},
 {"name":"bot","values":{"host":"https://h2"},"secrets":{"token":"SECRET-B"}}]}`

func TestRenderEqualsApplyOnEmptyFile(t *testing.T) {
	st, err := readConfigState(strings.NewReader(runtimeState))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "sub", "config.yaml")
	y := testYAMLConfig(path)
	got, err := y.Render(st)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("Render가 파일을 만들었다")
	}
	if _, err := y.Apply(st); err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile(path)
	if string(got) != string(want) {
		t.Fatalf("Render != Apply\n%s\n---\n%s", got, want)
	}
}

func TestApplyRuntimeConfigInjectsAndRefuses(t *testing.T) {
	t.Setenv(RuntimeConfigEnv, runtimeState)
	t.Setenv("X_CLI_CONFIG_DATA", "")
	rt, err := ApplyRuntimeConfig(testYAMLConfig(""), "X_CLI_CONFIG_DATA")
	if err != nil || !rt.Active() {
		t.Fatalf("err=%v active=%v", err, rt != nil && rt.Active())
	}
	if _, ok := os.LookupEnv(RuntimeConfigEnv); ok {
		t.Fatal("HIVE_CLI_CONFIG가 남았다")
	}
	if v := os.Getenv("X_CLI_CONFIG_DATA"); !strings.Contains(v, "SECRET-A") || !strings.Contains(v, "profiles:") {
		t.Fatalf("data env가 비었다: %q", v)
	}
	a := rt.Wrap(testYAMLConfig(filepath.Join(t.TempDir(), "c.yaml")))
	if code, m, _ := run(t, a, "", "schema"); code != 0 || m["env_config"] != true {
		t.Fatalf("schema code=%d %v", code, m)
	}
	for _, sub := range []string{"get", "export", "verify"} {
		if code, m, _ := run(t, a, "", sub); code != 2 || m["error"].(map[string]any)["code"] != "env_config" {
			t.Fatalf("%s code=%d %v", sub, code, m)
		}
	}
	if code, _, _ := run(t, a, runtimeState, "apply"); code != 2 {
		t.Fatalf("apply code=%d", code)
	}
}

func TestApplyRuntimeConfigUnsetKeepsConfigCommands(t *testing.T) {
	t.Setenv(RuntimeConfigEnv, "")
	os.Unsetenv(RuntimeConfigEnv)
	rt, err := ApplyRuntimeConfig(testYAMLConfig(""), "X_CLI_CONFIG_DATA")
	if err != nil || rt.Active() {
		t.Fatal("env가 없는데 활성화됐다")
	}
	a := rt.Wrap(testYAMLConfig(filepath.Join(t.TempDir(), "c.yaml")))
	if code, m, _ := run(t, a, "", "get"); code != 0 || m["profiles"] == nil {
		t.Fatalf("get code=%d %v", code, m)
	}
	if code, m, _ := run(t, a, "", "schema"); code != 0 || m["env_config"] != true {
		t.Fatalf("schema %v", m)
	}
}

func TestApplyRuntimeConfigErrorsHideValues(t *testing.T) {
	for _, in := range []string{`{"profiles":[{"name":"w","values":{"host":"h","bogus":"LEAK-ME"}}]}`, `{not json LEAK-ME`} {
		t.Setenv(RuntimeConfigEnv, in)
		_, err := ApplyRuntimeConfig(testYAMLConfig(""), "X_CLI_CONFIG_DATA")
		if err == nil || strings.Contains(err.Error(), "LEAK-ME") {
			t.Fatalf("err=%v", err)
		}
	}
}
