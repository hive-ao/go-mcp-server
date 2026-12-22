// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for grafana-mcp on
// top of grafana-cli's own config file (.grafana-cli/config.yaml in the home directory).
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the grafana-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
func New(bin, path string) *climcp.YAMLConfig {
	return &climcp.YAMLConfig{
		HomeRel:      ".grafana-cli/config.yaml",
		Layout:       climcp.LayoutDefaultFallback,
		DefaultKey:   "profile",
		Bin:          bin,
		VerifyArgs:   []string{"folder", "list"},
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{climcp.KeyAuth("token")},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "host", Label: "Grafana 주소", Kind: "text", Required: true, Help: "Grafana 인스턴스 URL"}},
			{ConfigField: climcp.ConfigField{Key: "token", Label: "서비스 계정 토큰", Kind: "secret", Required: true, Help: "Grafana Service Account Token"}},
		},
	}
}
