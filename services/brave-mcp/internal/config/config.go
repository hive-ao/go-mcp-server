// @author Seok Kyun. Choi.
// @since 2026-12-10
// Package config implements the Hive `config` command contract for brave-mcp on
// top of brave-cli's own config file (.brave-cli/config.yaml in the home directory).
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the brave-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
//
// brave-cli has no profiles and keeps its keys at the root of the file, so the
// configuration is one profile "default" (climcp.LayoutRoot). `config verify`
// runs one web search, which spends one call of the plan's quota.
func New(bin, path string) *climcp.YAMLConfig {
	return &climcp.YAMLConfig{
		HomeRel:      ".brave-cli/config.yaml",
		Layout:       climcp.LayoutRoot,
		Bin:          bin,
		VerifyArgs:   []string{"web", "brave", "--count", "1"},
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{climcp.KeyAuth("token")},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "token", Label: "구독 토큰", Kind: "secret", Required: true, Help: "Brave Search API 대시보드의 구독 토큰(X-Subscription-Token)"}},
			{ConfigField: climcp.ConfigField{Key: "country", Label: "기본 국가", Kind: "text", Help: "검색 기본 국가 코드(KR·US·ALL …). 비우면 API 기본값"}},
			{ConfigField: climcp.ConfigField{Key: "search_lang", Label: "기본 검색 언어", Kind: "text", Help: "ko·en …. 비우면 API 기본값"}},
			{ConfigField: climcp.ConfigField{Key: "ui_lang", Label: "기본 UI 언어", Kind: "text", Help: "ko-KR·en-US …. 비우면 API 기본값"}},
			{ConfigField: climcp.ConfigField{Key: "safesearch", Label: "세이프서치", Kind: "choice", Choices: []string{"off", "moderate", "strict"}, Help: "비우면 API 기본값. 이미지 검색은 off·strict만 받는다"}},
			{ConfigField: climcp.ConfigField{Key: "timeout", Label: "요청 제한(초)", Kind: "text", Help: "비우면 30초"}, Int: true},
		},
	}
}
