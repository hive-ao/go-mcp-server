// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for slack-mcp on
// top of slack-cli's own config file (.slack-cli/config.yaml in the home directory).
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the slack-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
func New(bin, path string) *climcp.YAMLConfig {
	return &climcp.YAMLConfig{
		HomeRel:      ".slack-cli/config.yaml",
		Layout:       climcp.LayoutDefaultFallback,
		DefaultKey:   "profile",
		Bin:          bin,
		VerifyArgs:   []string{"channel", "list", "--limit", "1"},
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{climcp.KeyAuth("bot_token")},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "bot_token", Label: "봇 토큰", Kind: "secret", Required: true, Help: "Bot User OAuth Token — xoxb로 시작하는 봇 토큰"}},
		},
	}
}
