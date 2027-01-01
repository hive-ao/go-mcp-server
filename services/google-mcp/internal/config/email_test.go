// @author Seok Kyun. Choi.
// @since 2027-01-01
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	gmailOK    = `echo '{"status":"success","data":{"emailAddress":"a@example.com"}}'`
	calendarOK = `echo '{"status":"success","data":{"calendars":[{"id":"other@example.com"},{"id":"b@example.com","primary":true}]}}'`
	driveOK    = `echo '{"status":"success","data":{"user":{"emailAddress":"c@example.com"}}}'`
	denied     = `echo '{"status":"error","error":{"code":"forbidden","message":"insufficient scope"}}'`
)

// emailCLI answers each email command with the given shell line.
func emailCLI(t *testing.T, auth, gmail, calendar, drive string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "google-cli")
	script := `#!/bin/sh
echo "$@" >> "$0.calls"
case "$*" in
*"auth status"*) ` + auth + ` ;;
*"gmail profile"*) ` + gmail + ` ;;
*"calendar list"*) ` + calendar + ` ;;
*"drive about"*) ` + drive + ` ;;
esac
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

const authOK = `echo '{"status":"success","data":{"loggedIn":true}}'`

type verified struct {
	OK     bool           `json:"ok"`
	Detail map[string]any `json:"detail"`
}

func verify(t *testing.T, bin, path string, args ...string) (verified, string) {
	t.Helper()
	_, out := run(t, New(bin, path), "", append([]string{"verify"}, args...)...)
	var v verified
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return v, out
}

func TestVerifyNamesTheAccount(t *testing.T) {
	for name, c := range map[string]struct {
		gmail, calendar, drive string
		want                   any
		calls                  int
	}{
		"gmail":         {gmailOK, calendarOK, driveOK, "a@example.com", 2},
		"calendar only": {denied, calendarOK, denied, "b@example.com", 3},
		"drive only":    {denied, denied, driveOK, "c@example.com", 4},
		"none":          {denied, denied, denied, nil, 4},
		"not an address": {
			`echo '{"status":"success","data":{"emailAddress":"A <a@example.com>"}}'`,
			`echo '{"status":"success","data":{"calendars":[{"id":"primary","primary":true}]}}'`,
			driveOK, "c@example.com", 4,
		},
		"no primary calendar": {denied,
			`echo '{"status":"success","data":{"calendars":[{"id":"other@example.com"}]}}'`,
			denied, nil, 4,
		},
	} {
		t.Run(name, func(t *testing.T) {
			bin := emailCLI(t, authOK, c.gmail, c.calendar, c.drive)
			v, out := verify(t, bin, writeConfig(t, sample))
			if !v.OK || v.Detail["email"] != c.want {
				t.Fatalf("want email %v: %s", c.want, out)
			}
			if got := strings.Count(calls(bin), "\n"); got != c.calls {
				t.Fatalf("want %d calls: %s", c.calls, calls(bin))
			}
			for _, secret := range []string{"s3cret-value", "rt-old-value"} {
				if strings.Contains(out, secret) {
					t.Fatalf("secret in the answer: %s", out)
				}
			}
		})
	}
}

func TestVerifyAsksTheEmailOfTheSameProfileAndFile(t *testing.T) {
	path := writeConfig(t, sample+`profiles:
  work:
    client_id: app-w
    client_secret: cs-w
    refresh_token: rt-w
`)
	bin := emailCLI(t, authOK, denied, denied, driveOK)
	if v, out := verify(t, bin, path, "--profile", "work"); v.Detail["email"] != "c@example.com" {
		t.Fatalf("%s", out)
	}
	lines := strings.Split(strings.TrimSpace(calls(bin)), "\n")
	if len(lines) != 4 {
		t.Fatalf("want 4 calls: %v", lines)
	}
	for _, line := range lines {
		if !strings.HasPrefix(line, "--config "+path+" --profile work ") {
			t.Fatalf("call without the file and profile: %s", line)
		}
	}
}

func TestVerifyDoesNotWaitForTheEmail(t *testing.T) {
	// exec: the limit kills the shell, so sleep must not be its child.
	const hang = `exec sleep 60`
	bin := emailCLI(t, authOK, hang, hang, hang)
	start := time.Now()
	v, out := verify(t, bin, writeConfig(t, sample))
	if !v.OK || v.Detail["email"] != nil {
		t.Fatalf("%s", out)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Fatalf("verify took %s", took)
	}
}

func TestVerifyAsksNoEmailWhenItFails(t *testing.T) {
	for name, content := range map[string]string{
		"refused token": sample,
		"empty fields":  "default:\n  client_id: app-1\n",
	} {
		t.Run(name, func(t *testing.T) {
			bin := emailCLI(t, denied, gmailOK, calendarOK, driveOK)
			v, out := verify(t, bin, writeConfig(t, content))
			if v.OK || v.Detail["email"] != nil {
				t.Fatalf("%s", out)
			}
			for _, cmd := range []string{"gmail", "calendar", "drive"} {
				if strings.Contains(calls(bin), cmd) {
					t.Fatalf("asked for an email: %s", calls(bin))
				}
			}
		})
	}
}
