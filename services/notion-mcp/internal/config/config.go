// @author Seok Kyun. Choi.
// @since 2026-12-10
// Package config implements the Hive `config` command contract for notion-mcp on
// top of notion-cli's own config file (.notion-cli/config.yaml in the home directory).
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the notion-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
//
// notion-cli keeps the profile "default" in the default section and the other
// workspaces in profiles.<name> (climcp.LayoutDefaultSection). `config verify`
// reads the bot user of the token (`user me`), which also shows the workspace
// the token belongs to.
func New(bin, path string) *climcp.YAMLConfig {
	return &climcp.YAMLConfig{
		HomeRel:      ".notion-cli/config.yaml",
		Layout:       climcp.LayoutDefaultSection,
		Bin:          bin,
		VerifyArgs:   []string{"user", "me"},
		DetailKeys:   []string{"name"},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{climcp.KeyAuth("token")},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "token", Label: "내부 통합 토큰", Kind: "secret", Required: true, Help: "노션 › 설정 › 연결 › 통합 개발에서 만든 내부 통합의 시크릿. 통합이 읽을 페이지·데이터베이스는 노션에서 그 통합에 연결(공유)해야 한다"}},
			{ConfigField: climcp.ConfigField{Key: "url", Label: "API 주소", Kind: "text", Default: "https://api.notion.com", Help: "비우면 공식 API 주소"}},
			{ConfigField: climcp.ConfigField{Key: "version", Label: "Notion-Version", Kind: "text", Default: "2022-06-28", Help: "API 버전 헤더. 비우면 2022-06-28"}},
			{ConfigField: climcp.ConfigField{Key: "timeout", Label: "요청 제한(초)", Kind: "text", Help: "비우면 30초"}, Int: true},
		},
	}
}
