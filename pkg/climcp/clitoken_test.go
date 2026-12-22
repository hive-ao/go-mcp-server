// @author Seok Kyun. Choi.
// @since 2026-12-22
package climcp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// tokenCLI is a stand-in CLI: profile "stale" holds a rotated token, profile
// "broken" fails every call, the others have a token that is not newer. Every
// call is appended to the .calls file next to the script.
func tokenCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "cli")
	script := `#!/bin/sh
echo "$@" >> "$0.calls"
case "$*" in
  *"--profile broken"*) echo '{"status":"error","error":{"code":"auth","message":"not logged in"}}'; exit 1 ;;
  *"--profile stale auth status"*) echo '{"status":"success","data":{"refreshTokenRotated":true}}' ;;
  *"auth status"*) echo '{"status":"success","data":{"refreshTokenRotated":false}}' ;;
  *"auth export"*) echo '{"status":"success","data":{"refresh_token":"rt-from-cli"}}' ;;
esac
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func tokenState() ConfigState {
	with := func(name string) ConfigProfile {
		return ConfigProfile{Name: name, SecretsSet: []string{"refresh_token"}, Secrets: map[string]string{"refresh_token": "rt-" + name}}
	}
	return ConfigState{Profiles: []ConfigProfile{with("fresh"), with("stale"), with("broken"), {Name: "empty"}}}
}

func TestCLITokenExportPerProfile(t *testing.T) {
	bin := tokenCLI(t)
	st := tokenState()
	CLIToken{Bin: bin, Args: []string{"--config", "c.yaml"}}.Export(context.Background(), &st, "refresh_token", true)

	want := []string{"rt-fresh", "rt-from-cli", "rt-broken", "rt-from-cli"}
	for i, p := range st.Profiles {
		if got := p.Secrets["refresh_token"]; got != want[i] {
			t.Errorf("%s: refresh_token = %q, want %q", p.Name, got, want[i])
		}
		if len(p.SecretsSet) != 1 {
			t.Errorf("%s: secrets_set = %v", p.Name, p.SecretsSet)
		}
	}
	calls, _ := os.ReadFile(bin + ".calls")
	for _, line := range []string{"--config c.yaml --profile fresh auth status", "--config c.yaml --profile empty auth export"} {
		if !strings.Contains(string(calls), line) {
			t.Errorf("calls lack %q:\n%s", line, calls)
		}
	}
	if strings.Contains(string(calls), "--profile fresh auth export") {
		t.Errorf("a current token must not be exported:\n%s", calls)
	}
}

func TestCLITokenWithoutProfilesPassesNoFlag(t *testing.T) {
	bin := tokenCLI(t)
	st := ConfigState{Profiles: []ConfigProfile{{Name: "default"}}}
	CLIToken{Bin: bin}.Export(context.Background(), &st, "refresh_token", false)
	calls, _ := os.ReadFile(bin + ".calls")
	if st.Profiles[0].Secrets["refresh_token"] != "rt-from-cli" || strings.Contains(string(calls), "--profile") {
		t.Errorf("state = %+v, calls = %s", st, calls)
	}
}

func TestCLITokenWithoutCLIKeepsConfig(t *testing.T) {
	for _, bin := range []string{"", filepath.Join(t.TempDir(), "missing")} {
		st := tokenState()
		c := CLIToken{Bin: bin}
		c.Export(context.Background(), &st, "refresh_token", true)
		if st.Profiles[1].Secrets["refresh_token"] != "rt-stale" || st.Profiles[3].Secrets != nil || c.Rotated(context.Background(), "stale") {
			t.Errorf("bin %q changed the state: %+v", bin, st)
		}
	}
}
