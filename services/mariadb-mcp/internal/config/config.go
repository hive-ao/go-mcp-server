// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for mariadb-mcp on
// top of mariadb-cli's own config file (.mariadb-cli/config.yaml in the home directory).
package config

import "github.com/hive-ao/go-mcp-server/pkg/climcp"

// New returns the `config` adapter. bin is the mariadb-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
func New(bin, path string) *climcp.YAMLConfig {
	return &climcp.YAMLConfig{
		HomeRel:      ".mariadb-cli/config.yaml",
		Layout:       climcp.LayoutDefaultSection,
		Bin:          bin,
		VerifyArgs:   []string{"query", "--sql", "SELECT 1"},
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{{Method: climcp.AuthKey, Label: "계정·비밀번호", Fields: []string{"user", "password"}, Ready: true}},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "host", Label: "DB 호스트", Kind: "text", Required: true, Help: "MariaDB/MySQL 서버 주소"}},
			{ConfigField: climcp.ConfigField{Key: "port", Label: "포트", Kind: "text", Default: "3306", Help: "비우면 3306"}, Int: true},
			{ConfigField: climcp.ConfigField{Key: "user", Label: "사용자", Kind: "text", Required: true, Help: "읽기 전용 계정을 권장"}},
			{ConfigField: climcp.ConfigField{Key: "password", Label: "비밀번호", Kind: "secret"}},
			{ConfigField: climcp.ConfigField{Key: "database", Label: "데이터베이스", Kind: "text", Help: "선택"}},
			{ConfigField: climcp.ConfigField{Key: "timeout", Label: "제한 시간(초)", Kind: "text", Help: "접속·실행 제한. 비우면 30"}, Int: true},
		},
	}
}
