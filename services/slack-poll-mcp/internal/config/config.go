// @author Seok Kyun. Choi.
// @since 2026-08-23

// Package config loads slack-poll-mcp's config.yaml, including its list of
// poll targets. It is read once at startup and re-read whenever cmd/main.go
// detects the file has changed — there is no MCP tool that can add, remove,
// or edit a target, since that would mean handing a Slack bot token to
// whatever MCP client is connected (see docs/event-mcp-design.md).
package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// defaultEventType is used when a Target doesn't set event_type. There is
// only one resource kind (channel messages) in this service, unlike
// github-poll-mcp's per-resource default, so this is a fixed constant
// rather than derived from a resource field.
const defaultEventType = "message_received"

// Target is one poll target as declared in config.yaml — one Slack channel.
type Target struct {
	ID           string `yaml:"id"`
	ChannelID    string `yaml:"channel_id"`
	TokenEnv     string `yaml:"token_env"`
	PollInterval string `yaml:"poll_interval"`
	EventType    string `yaml:"event_type"`
}

// Interval parses PollInterval, defaulting to 30s when unset.
func (t Target) Interval() (time.Duration, error) {
	if t.PollInterval == "" {
		return 30 * time.Second, nil
	}
	return time.ParseDuration(t.PollInterval)
}

// EventTypeOrDefault returns EventType, defaulting to defaultEventType when unset.
func (t Target) EventTypeOrDefault() string {
	if t.EventType != "" {
		return t.EventType
	}
	return defaultEventType
}

// Fingerprint returns an opaque string that changes whenever any field
// Manager should react to (by restarting the target) changes. It's used as
// scheduler.Target.Fingerprint. It intentionally does not include the
// token's live value (only the env var name) — a token rotation without any
// other config.yaml change won't restart the target until the next process
// restart.
func (t Target) Fingerprint() string {
	interval, _ := t.Interval() // already validated by Config.Validate before this is called
	return t.ChannelID + "\x00" + t.TokenEnv + "\x00" + t.EventTypeOrDefault() + "\x00" + interval.String()
}

// Config is slack-poll-mcp's config.yaml.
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
		cfg.Listen = ":8087"
	}
	if cfg.DBPath == "" {
		cfg.DBPath = "slack-poll-mcp.db"
	}
	return cfg, nil
}

// Validate checks that every target has a unique, non-empty ID, a non-empty
// channel_id, a resolvable token env var, and a parseable poll_interval, and
// that the top-level reload_interval parses. cmd/main.go calls this before
// applying a (re)loaded Config so a mistake in config.yaml never tears down
// already-running targets.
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

		if t.ChannelID == "" {
			return fmt.Errorf("%s: channel_id가 비어 있습니다", t.ID)
		}
		if t.TokenEnv == "" {
			return fmt.Errorf("%s: token_env가 비어 있습니다", t.ID)
		}
		if os.Getenv(t.TokenEnv) == "" {
			return fmt.Errorf("%s: 환경변수 %s가 비어 있습니다", t.ID, t.TokenEnv)
		}
		if _, err := t.Interval(); err != nil {
			return fmt.Errorf("%s: poll_interval을 해석할 수 없습니다: %w", t.ID, err)
		}
	}
	return nil
}
