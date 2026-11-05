// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for kafka-mcp on
// top of kafka-cli's own config file (.kafka-cli/config.yaml in the home directory).
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the kafka-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
func New(bin, path string) *climcp.YAMLConfig {
	return &climcp.YAMLConfig{
		HomeRel:      ".kafka-cli/config.yaml",
		Layout:       climcp.LayoutDefaultFallback,
		DefaultKey:   "profile",
		Bin:          bin,
		VerifyArgs:   []string{"cluster", "info"},
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "bootstrap_servers", Label: "Bootstrap 서버", Kind: "text", Required: true, Help: "host:port를 쉼표로 구분"}, List: true},
			{ConfigField: climcp.ConfigField{Key: "client_id", Label: "클라이언트 ID", Kind: "text"}},
		},
	}
}
