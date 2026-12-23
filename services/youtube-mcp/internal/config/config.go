// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for youtube-mcp on
// top of youtube-cli's own config file (.youtube-cli/config.yaml in the home directory).
//
// Each profile is one channel account and connects in one of three ways: a
// Google login through Hive Cloud (no key, no client), a login with the user's
// own OAuth client, or the client JSON file of an older connection.
package config

import (
	"context"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"gopkg.in/yaml.v3"
)

// legacyChannelKey is the value older connections stored for the one channel
// profile the adapter had; it is now the profile's name.
const legacyChannelKey = "profile"

// Config is the ConfigAdapter for youtube-cli.
type Config struct {
	*climcp.HiveLogin
}

// New returns the `config` adapter. bin is the youtube-cli executable (it may be
// empty: the login is then not ready, export has only the file's tokens and
// verify fails); path is the config file (empty means the CLI's default).
func New(bin, path string) *Config {
	var args []string
	if path != "" {
		args = []string{"--config", path}
	}
	y := &climcp.YAMLConfig{
		HomeRel:      ".youtube-cli/config.yaml",
		Layout:       climcp.LayoutDefaultFallback,
		DefaultKey:   "profile",
		AliasDefault: true,
		Bin:          bin,
		VerifyArgs:   []string{"channel", "view"},
		DetailKeys:   []string{"title", "id"},
		Path:         path,
		ExplicitPath: path != "",
		// default.profile naming no entry selects a token file of an older
		// connection, which the profile "default" stands for.
		Declared: func(root, entry *yaml.Node) bool {
			name := climcp.YAMLScalarOf(entry, "profile")
			return name != "" && climcp.YAMLMapGet(climcp.YAMLMapGet(root, "profiles"), name) == nil
		},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "client_secret_file", Label: "OAuth 클라이언트 파일", Kind: "file", Help: "내 Google OAuth 클라이언트(데스크톱 앱) JSON 경로. 비우면 구글 로그인(~/.youtube-cli/client_secret.json이 있으면 그것)"}},
			{ConfigField: climcp.ConfigField{Key: "client_id", Label: "클라이언트 ID", Kind: "text", Help: "내 OAuth 클라이언트(데스크톱 앱) ID. 비우면 구글 로그인"}},
			{ConfigField: climcp.ConfigField{Key: "client_secret", Label: "클라이언트 시크릿", Kind: "secret", Help: "그 OAuth 클라이언트의 secret (GOCSPX-…)"}},
			{ConfigField: climcp.ConfigField{Key: "refresh_token", Label: "리프레시 토큰", Kind: "secret", Help: "로그인이 채운다"}},
		},
	}
	return &Config{climcp.NewHiveLogin(y, climcp.HiveLoginOptions{
		Args:       args,
		ClientKeys: []string{"client_id", "client_secret", "client_secret_file"},
		Others: []climcp.ConfigAuth{
			{Method: climcp.AuthLogin, ID: "own", Label: "내 클라이언트로 로그인", Fields: []string{"client_id", "client_secret"}, Ready: true},
			{Method: climcp.AuthKey, Label: "OAuth 클라이언트 파일", Fields: []string{"client_secret_file"}, Ready: true},
		},
	})}
}

// upgrade names the one profile of an older connection after its channel
// profile, which is how youtube-cli reads its token file.
func upgrade(st climcp.ConfigState) climcp.ConfigState {
	if len(st.Profiles) != 1 || st.Profiles[0].Values[legacyChannelKey] == "" {
		return dropLegacy(st)
	}
	p := st.Profiles[0]
	if p.Name == "default" {
		p.Name, p.Default = p.Values[legacyChannelKey], true
	}
	return dropLegacy(climcp.ConfigState{Profiles: []climcp.ConfigProfile{p}, Lists: st.Lists})
}

func dropLegacy(st climcp.ConfigState) climcp.ConfigState {
	out := climcp.ConfigState{Lists: st.Lists}
	for _, p := range st.Profiles {
		values := map[string]string{}
		for k, v := range p.Values {
			if k != legacyChannelKey {
				values[k] = v
			}
		}
		p.Values = values
		out.Profiles = append(out.Profiles, p)
	}
	return out
}

// Apply implements climcp.ConfigAdapter.
func (c *Config) Apply(st climcp.ConfigState) (climcp.ConfigApplyResult, error) {
	return c.HiveLogin.Apply(upgrade(st))
}

// Render implements climcp.ConfigRenderer.
func (c *Config) Render(st climcp.ConfigState) ([]byte, error) {
	return c.HiveLogin.Render(upgrade(st))
}

// Verify implements climcp.ConfigAdapter.
func (c *Config) Verify(ctx context.Context, profile string) (climcp.ConfigVerifyResult, error) {
	return c.HiveLogin.Verify(ctx, profile)
}
