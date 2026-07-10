// @author Seok Kyun. Choi.
// @since 2026-07-09

// Package config loads mariadb-poll-mcp's config.yaml, including its list
// of poll targets. It is read once at startup and re-read whenever
// cmd/main.go detects the file has changed (see the root README's "hot
// reload" section) — there is no MCP tool that can add, remove, or edit a
// target, since that would mean handing DB connection strings to whatever
// MCP client is connected (see docs/event-mcp-design.md).
package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Target is one poll target as declared in config.yaml.
type Target struct {
	ID              string `yaml:"id"`
	DSN             string `yaml:"dsn"`
	Query           string `yaml:"query"`
	TimestampColumn string `yaml:"timestamp_column"`
	PKColumn        string `yaml:"pk_column"`
	EventType       string `yaml:"event_type"`
	PollInterval    string `yaml:"poll_interval"`
}

// Interval parses PollInterval, defaulting to 30s when unset.
func (t Target) Interval() (time.Duration, error) {
	if t.PollInterval == "" {
		return 30 * time.Second, nil
	}
	return time.ParseDuration(t.PollInterval)
}

// EventTypeOrDefault returns EventType, defaulting to "row_changed" when unset.
func (t Target) EventTypeOrDefault() string {
	if t.EventType == "" {
		return "row_changed"
	}
	return t.EventType
}

// Fingerprint returns an opaque string that changes whenever any field
// Manager should react to (by restarting the target) changes. It's used
// as scheduler.Target.Fingerprint.
func (t Target) Fingerprint() string {
	interval, _ := t.Interval() // already validated by Config.Validate before this is called
	return t.DSN + "\x00" + t.Query + "\x00" + t.TimestampColumn + "\x00" +
		t.PKColumn + "\x00" + t.EventTypeOrDefault() + "\x00" + interval.String()
}

// Config is mariadb-poll-mcp's config.yaml.
type Config struct {
	Listen         string   `yaml:"listen"`
	DBPath         string   `yaml:"db_path"`
	ReloadInterval string   `yaml:"reload_interval"`
	Targets        []Target `yaml:"targets"`
}

// ReloadIntervalDuration parses c.ReloadInterval, defaulting to 10s when unset.
func (c Config) ReloadIntervalDuration() (time.Duration, error) {
	if c.ReloadInterval == "" {
		return 10 * time.Second, nil
	}
	return time.ParseDuration(c.ReloadInterval)
}

// Load reads and parses the config.yaml at path, applying defaults.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("설정 파일을 파싱할 수 없습니다: %w", err)
	}

	if cfg.Listen == "" {
		cfg.Listen = ":8081"
	}
	if cfg.DBPath == "" {
		cfg.DBPath = "mariadb-poll-mcp.db"
	}
	return cfg, nil
}

// Validate checks that every target has a unique, non-empty ID and a
// parseable poll_interval, and that the top-level reload_interval parses.
// cmd/main.go calls this before applying a (re)loaded Config so a mistake
// in config.yaml never tears down already-running targets.
func (c Config) Validate() error {
	if _, err := c.ReloadIntervalDuration(); err != nil {
		return fmt.Errorf("reload_interval을 해석할 수 없습니다: %w", err)
	}

	seen := make(map[string]bool, len(c.Targets))
	for _, t := range c.Targets {
		if t.ID == "" {
			return errors.New("targets[].id가 비어 있는 항목이 있습니다")
		}
		if seen[t.ID] {
			return fmt.Errorf("targets[].id가 중복되었습니다: %s", t.ID)
		}
		seen[t.ID] = true

		if t.DSN == "" {
			return fmt.Errorf("%s: dsn이 비어 있습니다", t.ID)
		}
		if _, err := t.Interval(); err != nil {
			return fmt.Errorf("%s: poll_interval을 해석할 수 없습니다: %w", t.ID, err)
		}
	}
	return nil
}
