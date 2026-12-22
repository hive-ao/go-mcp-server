// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for youtube-mcp on
// top of youtube-cli's own config file (.youtube-cli/config.yaml in the home directory).
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the youtube-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
func New(bin, path string) *climcp.YAMLConfig {
	return &climcp.YAMLConfig{
		HomeRel:      ".youtube-cli/config.yaml",
		Layout:       climcp.LayoutFlat,
		DefaultKey:   "",
		Bin:          bin,
		VerifyArgs:   []string{"channel", "view"},
		DetailKeys:   []string{"title", "id"},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{{Method: climcp.AuthKey, Label: "OAuth 클라이언트 파일", Fields: []string{"client_secret_file"}, Ready: true}},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "client_secret_file", Label: "OAuth 클라이언트 파일", Kind: "file", Help: "Google OAuth 클라이언트(데스크톱 앱) JSON 경로. 비우면 ~/.youtube-cli/client_secret.json"}},
			{ConfigField: climcp.ConfigField{Key: "profile", Label: "채널 프로필", Kind: "text", Help: "비우면 default 채널(토큰 token.json), 그 외는 token-<이름>.json"}},
		},
	}
}
