// @author Seok Kyun. Choi.
// @since 2026-07-09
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
	if cfg.Listen != ":8081" {
		t.Errorf("Listen = %q, want %q", cfg.Listen, ":8081")
	}
	if cfg.DBPath != "mariadb-poll-mcp.db" {
		t.Errorf("DBPath = %q, want %q", cfg.DBPath, "mariadb-poll-mcp.db")
	}
}

func TestLoadParsesTargets(t *testing.T) {
	path := writeConfig(t, `
targets:
  - id: orders
    dsn: "user:pass@tcp(127.0.0.1:3306)/mydb"
    query: "SELECT * FROM orders WHERE id > ? OR (id = ? AND id > ?) LIMIT ?"
    timestamp_column: updated_at
    pk_column: id
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.Targets) != 1 {
		t.Fatalf("len(Targets) = %d, want 1", len(cfg.Targets))
	}
	if cfg.Targets[0].ID != "orders" {
		t.Errorf("Targets[0].ID = %q, want %q", cfg.Targets[0].ID, "orders")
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
	if got := (Target{}).EventTypeOrDefault(); got != "row_changed" {
		t.Errorf("EventTypeOrDefault() = %q, want %q", got, "row_changed")
	}
}

func TestFingerprintChangesWhenContentChanges(t *testing.T) {
	base := Target{DSN: "dsn1", Query: "q1", TimestampColumn: "ts", PKColumn: "id"}
	same := base
	changed := base
	changed.Query = "q2"

	if base.Fingerprint() != same.Fingerprint() {
		t.Error("Fingerprint() differs for identical targets")
	}
	if base.Fingerprint() == changed.Fingerprint() {
		t.Error("Fingerprint() unchanged despite a different query")
	}
}

func TestValidateRejectsEmptyID(t *testing.T) {
	cfg := Config{Targets: []Target{{DSN: "d", Query: "q"}}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for an empty id")
	}
}

func TestValidateRejectsDuplicateID(t *testing.T) {
	cfg := Config{Targets: []Target{
		{ID: "a", DSN: "d1"},
		{ID: "a", DSN: "d2"},
	}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for a duplicate id")
	}
}

func TestValidateRejectsEmptyDSN(t *testing.T) {
	cfg := Config{Targets: []Target{{ID: "a"}}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for an empty dsn")
	}
}

func TestValidateRejectsBadPollInterval(t *testing.T) {
	cfg := Config{Targets: []Target{{ID: "a", DSN: "d", PollInterval: "not-a-duration"}}}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for an unparseable poll_interval")
	}
}

func TestValidateAcceptsWellFormedConfig(t *testing.T) {
	cfg := Config{Targets: []Target{
		{ID: "a", DSN: "d1", PollInterval: "30s"},
		{ID: "b", DSN: "d2"},
	}}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate() error = %v, want nil", err)
	}
}

func TestValidateRejectsBadReloadInterval(t *testing.T) {
	cfg := Config{ReloadInterval: "not-a-duration"}
	if err := cfg.Validate(); err == nil {
		t.Error("Validate() error = nil, want error for an unparseable reload_interval")
	}
}
