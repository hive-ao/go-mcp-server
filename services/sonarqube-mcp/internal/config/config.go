// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for sonarqube-mcp on
// top of sonar-cli's own config file (.sonar-cli/config.yaml in the home directory).
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the sonar-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
func New(bin, path string) *climcp.YAMLConfig {
	return &climcp.YAMLConfig{
		HomeRel:      ".sonar-cli/config.yaml",
		Layout:       climcp.LayoutDefaultSection,
		DefaultKey:   "",
		Bin:          bin,
		VerifyArgs:   []string{"project", "list"},
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{climcp.KeyAuth("token")},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "url", Label: "주소", Kind: "text", Required: true, Default: "http://localhost:9000", Help: "SonarQube Server 또는 Cloud(https://sonarcloud.io) 주소"}},
			{ConfigField: climcp.ConfigField{Key: "token", Label: "사용자 토큰", Kind: "secret", Required: true, Help: "My Account › Security에서 발급"}},
			{ConfigField: climcp.ConfigField{Key: "type", Label: "종류", Kind: "choice", Choices: []string{"server", "cloud"}, Help: "비우면 URL 호스트로 판단"}},
			{ConfigField: climcp.ConfigField{Key: "organization", Label: "조직 키", Kind: "text", Help: "Cloud일 때 필수"}},
		},
	}
}
