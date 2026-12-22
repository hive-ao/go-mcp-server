// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for github-mcp on
// top of github-cli's own config file (.github-cli/config.yaml in the home directory).
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the github-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
func New(bin, path string) *climcp.YAMLConfig {
	return &climcp.YAMLConfig{
		HomeRel:      ".github-cli/config.yaml",
		Layout:       climcp.LayoutDefaultFallback,
		DefaultKey:   "profile",
		Bin:          bin,
		VerifyArgs:   []string{"api", "user"},
		DetailKeys:   []string{"login", "name"},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{climcp.KeyAuth("token")},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "host", Label: "GitHub 주소", Kind: "text", Help: "GitHub Enterprise Server 주소. 비우면 github.com"}},
			{ConfigField: climcp.ConfigField{Key: "token", Label: "액세스 토큰", Kind: "secret", Required: true, Help: "Personal Access Token"}},
		},
	}
}
