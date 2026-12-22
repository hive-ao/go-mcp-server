// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for gitlab-mcp on
// top of gitlab-cli's own config file (.gitlab-cli/config.yaml in the home directory).
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the gitlab-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
func New(bin, path string) *climcp.YAMLConfig {
	return &climcp.YAMLConfig{
		HomeRel:      ".gitlab-cli/config.yaml",
		Layout:       climcp.LayoutDefaultFallback,
		DefaultKey:   "profile",
		Bin:          bin,
		VerifyArgs:   []string{"group", "list", "--per-page", "1"},
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{climcp.KeyAuth("token")},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "host", Label: "GitLab 주소", Kind: "text", Required: true, Help: "GitLab 인스턴스 URL"}},
			{ConfigField: climcp.ConfigField{Key: "token", Label: "액세스 토큰", Kind: "secret", Required: true, Help: "Personal Access Token"}},
		},
	}
}
