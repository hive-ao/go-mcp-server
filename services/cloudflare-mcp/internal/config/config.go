// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for cloudflare-mcp on
// top of cloudflare-cli's own config file (.cloudflare-cli/config.yaml in the home directory).
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the cloudflare-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
func New(bin, path string) *climcp.YAMLConfig {
	return &climcp.YAMLConfig{
		HomeRel:      ".cloudflare-cli/config.yaml",
		Layout:       climcp.LayoutProfilesOnly,
		DefaultKey:   "profile",
		Bin:          bin,
		VerifyArgs:   []string{"zone", "list"},
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{climcp.KeyAuth("api_token")},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "api_token", Label: "API 토큰", Kind: "secret", Required: true, Help: "최소 권한 Cloudflare API 토큰"}},
			{ConfigField: climcp.ConfigField{Key: "account_id", Label: "계정 ID", Kind: "text", Help: "비우면 토큰이 보는 계정이 하나일 때 그 계정"}},
		},
	}
}
