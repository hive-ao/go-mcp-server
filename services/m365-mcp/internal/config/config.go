// @author Seok Kyun. Choi.
// @since 2026-12-10
// Package config implements the Hive `config` command contract for m365-mcp on
// top of m365-cli's own config file (.m365-cli/config.yaml in the home
// directory).
//
// Microsoft may hand out a new refresh token every time one is used, and the
// old one stops working. m365-cli keeps the rotated token in its own token
// file, so the refresh_token in config.yaml (and the copy in Hive's key store)
// goes stale. This adapter lets Hive take the current value back in two ways:
// `config export` returns the rotated token in place of the stale one, and
// `config verify` reports detail.refresh_token_rotated so Hive knows to call
// `config export` and store the result.
package config

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// RotatedDetailKey is the `config verify` detail key that is true when the
// refresh token in the config file is stale and `config export` returns the
// current one.
const RotatedDetailKey = "refresh_token_rotated"

// Config is the ConfigAdapter for m365-cli. It wraps the generic YAML adapter
// and adds the refresh token rotation handling.
type Config struct {
	*climcp.YAMLConfig
	bin string
	// args selects the same config file for the m365-cli calls ("--config
	// <path>") when the user gave one.
	args []string
}

// New returns the `config` adapter. bin is the m365-cli executable used by
// `config verify` and the rotation check (it may be empty — only verify needs
// it); path is the config file (empty means the CLI's default).
func New(bin, path string) *Config {
	c := &Config{bin: bin}
	if path != "" {
		c.args = []string{"--config", path}
	}
	c.YAMLConfig = &climcp.YAMLConfig{
		HomeRel:      ".m365-cli/config.yaml",
		Layout:       climcp.LayoutFlat,
		Bin:          bin,
		VerifyArgs:   []string{"mail", "folders", "--limit", "1"},
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{{Method: climcp.AuthKey, Label: "직접 만든 키", Fields: []string{"client_id", "client_secret", "refresh_token"}, Ready: true}},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "client_id", Label: "클라이언트 ID", Kind: "text", Required: true, Help: "Azure 앱 등록의 Application (client) ID — 공용 클라이언트(리디렉션 URI http://localhost)로 등록한 앱"}},
			{ConfigField: climcp.ConfigField{Key: "client_secret", Label: "클라이언트 시크릿", Kind: "secret", Help: "공용 클라이언트면 비운다. 기밀 클라이언트로 등록했을 때만 채운다"}},
			{ConfigField: climcp.ConfigField{Key: "tenant", Label: "테넌트", Kind: "text", Default: "common", Help: "common(개인·회사 모두)·organizations·consumers·테넌트 ID·도메인. 비우면 common"}},
			{
				ConfigField: climcp.ConfigField{Key: "refresh_token", Label: "리프레시 토큰", Kind: "secret", Help: "m365-cli auth login으로 받은 토큰. Microsoft가 갱신 때 바꿔 줄 수 있어 config export가 최신 값을 돌려준다"},
				YAMLKey:     "refresh_token", Section: "auth",
			},
		},
	}
	return c
}

// rotatedToken asks m365-cli for the current refresh token when it differs
// from the one in the config file. ok is false when there is nothing newer or
// the CLI cannot say (no binary, not logged in) — the config value then stands.
func (c *Config) rotatedToken(ctx context.Context) (token string, ok bool) {
	if c.bin == "" || !c.rotated(ctx) {
		return "", false
	}
	data, err := climcp.Run(ctx, c.bin, append(append([]string{}, c.args...), "auth", "export"))
	if err != nil {
		return "", false
	}
	var out struct {
		RefreshToken string `json:"refresh_token"`
	}
	if json.Unmarshal(data, &out) != nil || strings.TrimSpace(out.RefreshToken) == "" {
		return "", false
	}
	return out.RefreshToken, true
}

// rotated reports whether `auth status` says the config copy is stale.
func (c *Config) rotated(ctx context.Context) bool {
	data, err := climcp.Run(ctx, c.bin, append(append([]string{}, c.args...), "auth", "status"))
	if err != nil {
		return false
	}
	var st struct {
		Rotated bool `json:"refreshTokenRotated"`
	}
	return json.Unmarshal(data, &st) == nil && st.Rotated
}

// Read implements climcp.ConfigAdapter. With secrets (config export) the
// refresh token is the rotated one when m365-cli holds a newer token than the
// config file; config get never calls the CLI.
func (c *Config) Read(includeSecrets bool) (climcp.ConfigState, error) {
	st, err := c.YAMLConfig.Read(includeSecrets)
	if err != nil || !includeSecrets {
		return st, err
	}
	token, ok := c.rotatedToken(context.Background())
	if !ok {
		return st, nil
	}
	for i := range st.Profiles {
		if st.Profiles[i].Secrets == nil {
			st.Profiles[i].Secrets = map[string]string{}
		}
		st.Profiles[i].Secrets["refresh_token"] = token
		if !contains(st.Profiles[i].SecretsSet, "refresh_token") {
			st.Profiles[i].SecretsSet = append(st.Profiles[i].SecretsSet, "refresh_token")
		}
	}
	return st, nil
}

// Verify implements climcp.ConfigAdapter. It runs a light read through the CLI
// and, when the refresh token has rotated, says so in detail and message so
// Hive re-imports it with `config export`. A missing key is ok=false with a
// hint instead of an error.
func (c *Config) Verify(ctx context.Context, profile string) (climcp.ConfigVerifyResult, error) {
	st, err := c.YAMLConfig.Read(true)
	if err == nil && !hasProfileSecret(st, "refresh_token") {
		return climcp.ConfigVerifyResult{
			OK:      false,
			Message: "리프레시 토큰이 없다 — m365-cli auth login으로 로그인하고 config export로 키 저장소에 넣는다 (회사 계정은 조직 관리자 동의가 필요할 수 있다)",
		}, nil
	}
	res, err := c.YAMLConfig.Verify(ctx, profile)
	if err != nil {
		return res, err
	}
	if c.bin != "" && c.rotated(ctx) {
		if res.Detail == nil {
			res.Detail = map[string]any{}
		}
		res.Detail[RotatedDetailKey] = true
		res.SecretsChanged = true
		res.Message += " — 리프레시 토큰이 회전됐다: config export로 새 값을 받아 키 저장소에 다시 넣어야 한다"
	}
	return res, nil
}

func hasProfileSecret(st climcp.ConfigState, key string) bool {
	for _, p := range st.Profiles {
		if contains(p.SecretsSet, key) {
			return true
		}
	}
	return false
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
