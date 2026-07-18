// @author Seok Kyun. Choi.
// @since 2026-07-19
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path
}

func TestLoadAppliesDefaults(t *testing.T) {
	path := writeConfig(t, "targets: []\n")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Listen != ":8086" {
		t.Errorf("Listen = %q, want %q", cfg.Listen, ":8086")
	}
	if cfg.DBPath != "dooray-poll-mcp.db" {
		t.Errorf("DBPath = %q, want %q", cfg.DBPath, "dooray-poll-mcp.db")
	}
}

func TestLoadParsesTargets(t *testing.T) {
	path := writeConfig(t, `
targets:
  - id: "DEV"
    host: "https://api.dooray.com"
    project_id: "1234567890123"
    token_env: DOORAY_POLL_TOKEN
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.Targets) != 1 {
		t.Fatalf("len(Targets) = %d, want 1", len(cfg.Targets))
	}
	if cfg.Targets[0].ProjectID != "1234567890123" {
		t.Errorf("Targets[0].ProjectID = %q, want %q", cfg.Targets[0].ProjectID, "1234567890123")
	}
}

func TestTargetIntervalDefault(t *testing.T) {
	d, err := (Target{}).Interval()
	if err != nil {
		t.Fatalf("Interval() error = %v", err)
	}
	if d.String() != "1m0s" {
		t.Errorf("Interval() = %v, want 1m0s", d)
	}
}

func TestTargetEventTypeDefault(t *testing.T) {
	if got := (Target{}).EventTypeOrDefault(); got != "post_changed" {
		t.Errorf("EventTypeOrDefault() = %q, want %q", got, "post_changed")
	}
}

func TestFingerprintChangesWhenContentChanges(t *testing.T) {
	base := Target{Host: "h", ProjectID: "p1", TokenEnv: "TOK"}
	same := base
	changed := base
	changed.ProjectID = "p2"

	if base.Fingerprint() != same.Fingerprint() {
		t.Error("Fingerprint() differs for identical targets")
	}
	if base.Fingerprint() == changed.Fingerprint() {
		t.Error("Fingerprint() unchanged despite a different project_id")
	}
}

func TestValidateRejectsEmptyID(t *testing.T) {
	t.Setenv("TOK", "x")
	cfg := Config{Targets: []Target{{Host: "h", ProjectID: "p", TokenEnv: "TOK"}}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for an empty id")
	}
}

func TestValidateRejectsDuplicateID(t *testing.T) {
	t.Setenv("TOK", "x")
	cfg := Config{Targets: []Target{
		{ID: "a", Host: "h", ProjectID: "p1", TokenEnv: "TOK"},
		{ID: "a", Host: "h", ProjectID: "p2", TokenEnv: "TOK"},
	}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for a duplicate id")
	}
}

func TestValidateRejectsMissingHostOrProjectID(t *testing.T) {
	t.Setenv("TOK", "x")
	cfg := Config{Targets: []Target{{ID: "a", ProjectID: "p", TokenEnv: "TOK"}}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for a missing host")
	}
}

func TestValidateRejectsUnsetTokenEnvValue(t *testing.T) {
	cfg := Config{Targets: []Target{{ID: "a", Host: "h", ProjectID: "p", TokenEnv: "DOORAY_POLL_MCP_TEST_UNSET_VAR"}}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error when the token_env variable is unset")
	}
}

func TestValidateRejectsBadPollInterval(t *testing.T) {
	t.Setenv("TOK", "x")
	cfg := Config{Targets: []Target{{ID: "a", Host: "h", ProjectID: "p", TokenEnv: "TOK", PollInterval: "not-a-duration"}}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for an unparseable poll_interval")
	}
}

func TestValidateAcceptsWellFormedConfig(t *testing.T) {
	t.Setenv("TOK", "x")
	cfg := Config{Targets: []Target{
		{ID: "a", Host: "h", ProjectID: "p", TokenEnv: "TOK", PollInterval: "30s"},
	}}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate() error = %v, want nil", err)
	}
}
