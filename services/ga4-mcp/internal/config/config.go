// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for ga4-mcp on
// top of ga4-cli's own config file (.ga4-cli/config.yaml in the home directory).
//
// Each profile is one connection and connects by a Google login through Hive
// Cloud (no key) or by a service account key file.
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the ga4-cli executable (it may be
// empty: the login is then not ready, export has only the file's tokens and
// verify fails); path is the config file (empty means the CLI's default).
func New(bin, path string) *climcp.HiveLogin {
	var args []string
	if path != "" {
		args = []string{"--config", path}
	}
	y := &climcp.YAMLConfig{
		HomeRel:      ".ga4-cli/config.yaml",
		Layout:       climcp.LayoutDefaultFallback,
		DefaultKey:   "profile",
		Bin:          bin,
		VerifyArgs:   []string{"account", "summaries"},
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "credentials_file", Label: "서비스 계정 키 파일", Kind: "file", Help: "서비스 계정 JSON 키 경로. 있으면 로그인보다 먼저 쓴다. 비우면 구글 로그인(그것도 없으면 Application Default Credentials)"}},
			{ConfigField: climcp.ConfigField{Key: "default_property", Label: "기본 속성 ID", Kind: "text", Help: "123456789 또는 properties/123456789"}},
			{ConfigField: climcp.ConfigField{Key: "refresh_token", Label: "리프레시 토큰", Kind: "secret", Help: "로그인이 채운다"}},
		},
	}
	return climcp.NewHiveLogin(y, climcp.HiveLoginOptions{
		Args:      args,
		KeyFields: []string{"credentials_file"},
		Others:    []climcp.ConfigAuth{{Method: climcp.AuthKey, Label: "서비스 계정 키", Fields: []string{"credentials_file"}, Ready: true}},
	})
}
