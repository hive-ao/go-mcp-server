// @author Seok Kyun. Choi.
// @since 2026-12-10
// Package config implements the Hive `config` command contract for google-mcp
// on top of google-cli's own config file (.google-cli/config.yaml in the home
// directory).
//
// google-cli signs in with OAuth 2.0 (installed app, loopback redirect and
// PKCE). Nobody ships a shared app: the user creates an OAuth client in their
// own Google Cloud project and registers client_id, client_secret and the
// refresh token that `google-cli auth login --print-refresh-token` prints in
// the Hive key store. The two secrets and the refresh token are secret
// fields, so Hive's settings screen offers "from a stored key". The scope
// level per product (gmail readonly, drive file, ...) is a plain choice
// field: pick the smallest level that does the job, then sign in again.
package config

import (
	"context"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// SignInGuide explains how to get the OAuth client and the refresh token.
// `config verify` returns it when a value is missing.
const SignInGuide = "구글 클라우드 콘솔에서 프로젝트를 만들고 쓸 API(Gmail·Chat·Calendar·Drive·Keep)를 켠 뒤, " +
	"OAuth 동의 화면을 구성하고 '데스크톱 앱' OAuth 클라이언트를 만든다. client_id·client_secret을 키 저장소에 등록해 설정에 넣고, " +
	"'google-cli auth login --print-refresh-token'으로 받은 리프레시 토큰도 키 저장소에 넣는다(동의 범위를 바꾸면 다시 로그인한다). " +
	"챗·킵 API는 워크스페이스(회사·학교) 계정에서만 되는 것으로 알려져 있다."

// scopeField is one product's consent level, stored as default.scopes.<service>.
func scopeField(service, label string, levels ...string) climcp.YAMLField {
	return climcp.YAMLField{
		ConfigField: climcp.ConfigField{
			Key: "scope_" + service, Label: label, Kind: "choice", Choices: levels,
			Help: "로그인에서 동의받을 수준 — 비우면 write. 바꾸면 google-cli auth login을 다시 한다",
		},
		YAMLKey: service, Section: "default.scopes",
	}
}

// Config is the ConfigAdapter for google-cli. It wraps the generic YAML
// adapter and makes `verify` explain a missing key instead of failing in the
// CLI.
type Config struct {
	*climcp.YAMLConfig
}

// New returns the `config` adapter. bin is the google-cli executable used by
// `config verify` (it may be empty — only verify needs it); path is the config
// file (empty means the CLI's default).
func New(bin, path string) *Config {
	return &Config{YAMLConfig: &climcp.YAMLConfig{
		HomeRel:      ".google-cli/config.yaml",
		Layout:       climcp.LayoutFlat,
		Bin:          bin,
		VerifyArgs:   []string{"auth", "status", "--verify"},
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Auth:         []climcp.ConfigAuth{{Method: climcp.AuthKey, Label: "직접 만든 키", Fields: []string{"client_id", "client_secret", "refresh_token"}, Ready: true}},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "client_id", Label: "클라이언트 ID", Kind: "text", Required: true, Help: "내 구글 클라우드 프로젝트의 OAuth 클라이언트(데스크톱 앱) ID — 예: 1234-abc.apps.googleusercontent.com"}},
			{ConfigField: climcp.ConfigField{Key: "client_secret", Label: "클라이언트 시크릿", Kind: "secret", Required: true, Help: "그 OAuth 클라이언트의 secret (GOCSPX-…)"}},
			{ConfigField: climcp.ConfigField{Key: "refresh_token", Label: "리프레시 토큰", Kind: "secret", Required: true, Help: "google-cli auth login --print-refresh-token으로 받은 토큰. 동의한 범위 안에서 모든 호출에 쓰인다"}},
			scopeField("gmail", "지메일 범위", "readonly", "compose", "modify", "write"),
			scopeField("calendar", "캘린더 범위", "readonly", "write"),
			scopeField("drive", "드라이브 범위", "readonly", "file", "write"),
			scopeField("chat", "챗 범위", "readonly", "write"),
			scopeField("keep", "킵 범위", "readonly", "write"),
		},
	}}
}

// Verify implements climcp.ConfigAdapter. A missing client or token is ok=false
// with SignInGuide; otherwise google-cli exchanges the refresh token for an
// access token (`auth status --verify`) and a refusal shows up as ok=false.
func (c *Config) Verify(ctx context.Context, profile string) (climcp.ConfigVerifyResult, error) {
	st, err := c.YAMLConfig.Read(true)
	if err == nil {
		var missing []string
		set := map[string]bool{}
		for _, p := range st.Profiles {
			for _, k := range p.SecretsSet {
				set[k] = true
			}
			if p.Values["client_id"] != "" {
				set["client_id"] = true
			}
		}
		for _, k := range []string{"client_id", "client_secret", "refresh_token"} {
			if !set[k] {
				missing = append(missing, k)
			}
		}
		if len(missing) > 0 {
			return climcp.ConfigVerifyResult{
				OK:      false,
				Message: "비어 있는 칸: " + join(missing) + "\n" + SignInGuide,
				Detail:  map[string]any{"missing": missing},
			}, nil
		}
	}
	return c.YAMLConfig.Verify(ctx, profile)
}

func join(list []string) string {
	out := ""
	for i, s := range list {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}
