// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for aws-mcp on
// top of aws-ro-cli's own config file (.aws-ro-cli/config.yaml in the home directory).
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the aws-ro-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
func New(bin, path string) *climcp.YAMLConfig {
	return &climcp.YAMLConfig{
		HomeRel:      ".aws-ro-cli/config.yaml",
		Layout:       climcp.LayoutProfilesOnly,
		DefaultKey:   "profile",
		Bin:          bin,
		VerifyArgs:   []string{"whoami"},
		DetailKeys:   []string{"Account", "Arn", "account", "arn"},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{climcp.KeyAuth("access_key_id", "secret_access_key")},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "access_key_id", Label: "Access Key ID", Kind: "secret", Required: true}},
			{ConfigField: climcp.ConfigField{Key: "secret_access_key", Label: "Secret Access Key", Kind: "secret", Required: true}},
			{ConfigField: climcp.ConfigField{Key: "region", Label: "리전", Kind: "text", Help: "예: ap-northeast-2"}},
		},
	}
}
