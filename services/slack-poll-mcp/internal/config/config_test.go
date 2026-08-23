// @author Seok Kyun. Choi.
// @since 2026-08-23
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
	if cfg.Listen != ":8087" {
		t.Errorf("Listen = %q, want %q", cfg.Listen, ":8087")
	}
	if cfg.DBPath != "slack-poll-mcp.db" {
		t.Errorf("DBPath = %q, want %q", cfg.DBPath, "slack-poll-mcp.db")
	}
}

func TestLoadParsesTargets(t *testing.T) {
	path := writeConfig(t, `
targets:
  - id: "C0AUU0HLL4X"
    channel_id: "C0AUU0HLL4X"
    token_env: SLACK_POLL_BOT_TOKEN
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.Targets) != 1 {
		t.Fatalf("len(Targets) = %d, want 1", len(cfg.Targets))
	}
	if cfg.Targets[0].ChannelID != "C0AUU0HLL4X" {
		t.Errorf("Targets[0].ChannelID = %q, want C0AUU0HLL4X", cfg.Targets[0].ChannelID)
	}
}

func TestTargetIntervalDefault(t *testing.T) {
	d, err := (Target{}).Interval()
	if err != nil {
		t.Fatalf("Interval() error = %v", err)
	}
	if d.String() != "30s" {
		t.Errorf("Interval() = %v, want 30s", d)
	}
}

func TestTargetEventTypeDefault(t *testing.T) {
	if got := (Target{}).EventTypeOrDefault(); got != "message_received" {
		t.Errorf("EventTypeOrDefault() = %q, want %q", got, "message_received")
	}
}

func TestTargetEventTypeExplicit(t *testing.T) {
	target := Target{EventType: "custom_event"}
	if got := target.EventTypeOrDefault(); got != "custom_event" {
		t.Errorf("EventTypeOrDefault() = %q, want %q", got, "custom_event")
	}
}

func TestFingerprintChangesWhenContentChanges(t *testing.T) {
	base := Target{ChannelID: "C1", TokenEnv: "TOK"}
	same := base
	changed := base
	changed.ChannelID = "C2"

	if base.Fingerprint() != same.Fingerprint() {
		t.Error("Fingerprint() differs for identical targets")
	}
	if base.Fingerprint() == changed.Fingerprint() {
		t.Error("Fingerprint() unchanged despite a different channel_id")
	}
}

func TestValidateRejectsEmptyID(t *testing.T) {
	t.Setenv("TOK", "x")
	cfg := Config{Targets: []Target{{ChannelID: "C1", TokenEnv: "TOK"}}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for an empty id")
	}
}

func TestValidateRejectsDuplicateID(t *testing.T) {
	t.Setenv("TOK", "x")
	cfg := Config{Targets: []Target{
		{ID: "a", ChannelID: "C1", TokenEnv: "TOK"},
		{ID: "a", ChannelID: "C2", TokenEnv: "TOK"},
	}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for a duplicate id")
	}
}

func TestValidateRejectsMissingChannelID(t *testing.T) {
	t.Setenv("TOK", "x")
	cfg := Config{Targets: []Target{{ID: "a", TokenEnv: "TOK"}}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for a missing channel_id")
	}
}

func TestValidateRejectsEmptyTokenEnv(t *testing.T) {
	cfg := Config{Targets: []Target{{ID: "a", ChannelID: "C1"}}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for an empty token_env")
	}
}

func TestValidateRejectsUnsetTokenEnvValue(t *testing.T) {
	cfg := Config{Targets: []Target{{ID: "a", ChannelID: "C1", TokenEnv: "SLACK_POLL_MCP_TEST_UNSET_VAR"}}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error when the token_env variable is unset")
	}
}

func TestValidateRejectsBadPollInterval(t *testing.T) {
	t.Setenv("TOK", "x")
	cfg := Config{Targets: []Target{{ID: "a", ChannelID: "C1", TokenEnv: "TOK", PollInterval: "not-a-duration"}}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for an unparseable poll_interval")
	}
}

func TestValidateRejectsBadReloadInterval(t *testing.T) {
	cfg := Config{ReloadInterval: "not-a-duration"}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for an unparseable reload_interval")
	}
}

func TestValidateAcceptsWellFormedConfig(t *testing.T) {
	t.Setenv("TOK", "x")
	cfg := Config{Targets: []Target{
		{ID: "a", ChannelID: "C1", TokenEnv: "TOK", PollInterval: "30s"},
		{ID: "b", ChannelID: "C2", TokenEnv: "TOK"},
	}}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate() error = %v, want nil", err)
	}
}
