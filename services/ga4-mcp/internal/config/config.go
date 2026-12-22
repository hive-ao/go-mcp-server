// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for ga4-mcp on
// top of ga4-cli's own config file (.ga4-cli/config.yaml in the home directory).
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the ga4-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
func New(bin, path string) *climcp.YAMLConfig {
	return &climcp.YAMLConfig{
		HomeRel:      ".ga4-cli/config.yaml",
		Layout:       climcp.LayoutDefaultFallback,
		DefaultKey:   "profile",
		Bin:          bin,
		VerifyArgs:   []string{"account", "summaries"},
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{{Method: climcp.AuthKey, Label: "서비스 계정 키", Fields: []string{"credentials_file"}, Ready: true}},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "credentials_file", Label: "서비스 계정 키 파일", Kind: "file", Help: "서비스 계정 JSON 키 경로. 비우면 Application Default Credentials"}},
			{ConfigField: climcp.ConfigField{Key: "default_property", Label: "기본 속성 ID", Kind: "text", Help: "123456789 또는 properties/123456789"}},
		},
	}
}
