// @author Seok Kyun. Choi.
// @since 2026-12-10
// Package config implements the Hive `config` command contract for google-mcp
// on top of google-cli's own config file (.google-cli/config.yaml in the home
// directory).
//
// Each profile is one Google account and connects in one of three ways: a
// login with the shared app built into google-cli, a login with the user's own
// OAuth client, or keys (client and refresh token) entered by hand. The
// refresh token a login obtains is kept by google-cli; `config export` puts it
// into the profile so Hive can store it.
package config

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// SignInGuide explains how to connect an account. `config verify` returns it
// when a value is missing.
const SignInGuide = "로그인: 'google-cli auth login --profile <이름>'(공용 앱이 준비됐으면 지메일·챗·캘린더는 클라이언트 없이 된다) 뒤 설정을 내보내면 토큰이 실린다. " +
	"내 클라이언트를 쓰거나 드라이브·킵이 필요하면 구글 클라우드 콘솔에서 쓸 API를 켜고 '데스크톱 앱' OAuth 클라이언트를 만들어 " +
	"client_id·client_secret을 설정에 넣은 뒤 로그인한다. 직접 넣으려면 'google-cli auth login --print-refresh-token'의 토큰을 refresh_token에 넣는다. " +
	"챗·킵 API는 워크스페이스(회사·학교) 계정에서만 되는 것으로 알려져 있다."

// services are the products with a consent level of their own.
var services = []string{"gmail", "calendar", "drive", "chat", "keep"}

// scopeField is one product's consent level, stored as default.scopes.<service>.
func scopeField(service, label string, levels ...string) climcp.YAMLField {
	return climcp.YAMLField{
		ConfigField: climcp.ConfigField{
			Key: "scope_" + service, Label: label, Kind: "choice", Choices: levels,
			Help: "로그인에서 동의받을 수준 — 비우면 write(공용 앱은 고른 서비스만, 하나도 안 고르면 캘린더만). 바꾸면 다시 로그인한다",
		},
		YAMLKey: service, Section: "default.scopes", ProfileSection: "scopes",
	}
}

// Config is the ConfigAdapter for google-cli. It wraps the generic YAML
// adapter with the shared app login, the tokens google-cli keeps and a
// `verify` that explains a missing key instead of failing in the CLI.
type Config struct {
	*climcp.YAMLConfig
	bin string
	// args selects the same config file for the google-cli calls ("--config
	// <path>") when the user gave one.
	args []string

	ready   sync.Once
	builtin bool
}

// builtinTimeout bounds the question whether the shared app is there.
const builtinTimeout = 5 * time.Second

// New returns the `config` adapter. bin is the google-cli executable (it may
// be empty: the shared app is then not ready, export has only the file's
// tokens and verify fails); path is the config file (empty means the CLI's
// default).
func New(bin, path string) *Config {
	c := &Config{bin: bin}
	if path != "" {
		c.args = []string{"--config", path}
	}
	c.YAMLConfig = &climcp.YAMLConfig{
		HomeRel:      ".google-cli/config.yaml",
		Layout:       climcp.LayoutDefaultFallback,
		DefaultKey:   "profile",
		AliasDefault: true,
		Bin:          bin,
		VerifyArgs:   []string{"auth", "status", "--verify"},
		DetailKeys:   []string{},
		Path:         path,
		ExplicitPath: path != "",
		Declared:     usesBuiltin,
		Fill:         fillProfile,
		Finish:       finishProfile(c.builtinReady),
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "client_id", Label: "클라이언트 ID", Kind: "text", Required: true, Help: "내 구글 클라우드 프로젝트의 OAuth 클라이언트(데스크톱 앱) ID — 예: 1234-abc.apps.googleusercontent.com. 비우면 공용 앱(지메일·챗·캘린더)"}},
			{ConfigField: climcp.ConfigField{Key: "client_secret", Label: "클라이언트 시크릿", Kind: "secret", Required: true, Help: "그 OAuth 클라이언트의 secret (GOCSPX-…)"}},
			{ConfigField: climcp.ConfigField{Key: "refresh_token", Label: "리프레시 토큰", Kind: "secret", Required: true, Help: "로그인이 채운다. 직접 넣으려면 google-cli auth login --print-refresh-token으로 받은 토큰"}},
		},
	}
	for i, label := range []string{"지메일 범위", "캘린더 범위", "드라이브 범위", "챗 범위", "킵 범위"} {
		levels := map[string][]string{
			"gmail": {"readonly", "compose", "modify", "write"},
			"drive": {"readonly", "file", "write"},
		}[services[i]]
		if levels == nil {
			levels = []string{"readonly", "write"}
		}
		c.YAMLConfig.Fields = append(c.YAMLConfig.Fields, scopeField(services[i], label, levels...))
	}
	return c
}

// builtinReady asks google-cli whether the shared app can be used. A CLI that
// is missing, too old or failing means it cannot.
func (c *Config) builtinReady() bool {
	c.ready.Do(func() {
		if c.bin == "" {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), builtinTimeout)
		defer cancel()
		data, err := climcp.Run(ctx, c.bin, []string{"auth", "builtin"})
		var out struct {
			Ready bool `json:"builtinClientReady"`
		}
		c.builtin = err == nil && json.Unmarshal(data, &out) == nil && out.Ready
	})
	return c.builtin
}

// auth sets the ways of connecting. It is left out of New so that running the
// server or reading the configuration does not call the CLI.
func (c *Config) auth() {
	token := []string{"refresh_token"}
	c.YAMLConfig.Auth = []climcp.ConfigAuth{
		{Method: climcp.AuthLogin, Label: "구글 로그인", Fills: token, Ready: c.builtinReady()},
		{Method: climcp.AuthLogin, ID: "own", Label: "내 클라이언트로 로그인", Fields: []string{"client_id", "client_secret"}, Fills: token, Ready: true},
		{Method: climcp.AuthKey, Label: "직접 만든 키", Fields: []string{"client_id", "client_secret", "refresh_token"}, Ready: true},
	}
}

// Schema implements climcp.ConfigAdapter.
func (c *Config) Schema() climcp.ConfigSchema {
	c.auth()
	return c.YAMLConfig.Schema()
}

// Apply implements climcp.ConfigAdapter.
func (c *Config) Apply(st climcp.ConfigState) (climcp.ConfigApplyResult, error) {
	c.auth()
	return c.YAMLConfig.Apply(st)
}

// Render implements climcp.ConfigRenderer.
func (c *Config) Render(st climcp.ConfigState) ([]byte, error) {
	c.auth()
	return c.YAMLConfig.Render(st)
}

// Read implements climcp.ConfigAdapter. With secrets (config export) a profile
// without a token, or with a stale one, gets the token google-cli holds;
// config get never calls the CLI.
func (c *Config) Read(includeSecrets bool) (climcp.ConfigState, error) {
	st, err := c.YAMLConfig.Read(includeSecrets)
	if err != nil || !includeSecrets {
		return st, err
	}
	token := climcp.CLIToken{Bin: c.bin, Args: c.args}
	alias := c.aliasName(st)
	for i := range st.Profiles {
		one := climcp.ConfigState{Profiles: st.Profiles[i : i+1]}
		// The CLI reaches the default section of an aliased profile only
		// without --profile.
		byName := alias == "" || st.Profiles[i].Name != "default"
		token.Export(context.Background(), &one, "refresh_token", byName)
	}
	return st, nil
}

// aliasName is the name default.profile gives the profile "default" when no
// profile of that name exists, else "".
func (c *Config) aliasName(st climcp.ConfigState) string {
	root, _, err := c.YAMLConfig.Entry("default")
	if err != nil {
		return ""
	}
	name := climcp.YAMLScalarOf(climcp.YAMLMapGet(root, "default"), "profile")
	if name == "default" {
		return ""
	}
	for _, p := range st.Profiles {
		if p.Name == name {
			return ""
		}
	}
	return name
}

// Verify implements climcp.ConfigAdapter for one profile. A missing client or
// token is ok=false with SignInGuide; otherwise google-cli exchanges the
// refresh token for an access token (`auth status --verify`) and a refusal
// shows up as ok=false.
func (c *Config) Verify(ctx context.Context, profile string) (climcp.ConfigVerifyResult, error) {
	st, err := c.YAMLConfig.Read(true)
	if err != nil {
		return c.YAMLConfig.Verify(ctx, profile)
	}
	var chosen *climcp.ConfigProfile
	for i := range st.Profiles {
		if p := &st.Profiles[i]; p.Name == profile || (profile == "" && p.Default) {
			chosen = p
		}
	}
	// A name the file does not know is left to the CLI; an empty file is not.
	if chosen != nil || len(st.Profiles) == 0 {
		if missing := c.missing(chosen); len(missing) > 0 {
			return climcp.ConfigVerifyResult{
				OK:      false,
				Message: "비어 있는 칸: " + strings.Join(missing, ", ") + "\n" + SignInGuide,
				Detail:  map[string]any{"missing": missing},
			}, nil
		}
	}
	if profile == "default" && c.aliasName(st) != "" {
		profile = ""
	}
	return c.YAMLConfig.Verify(ctx, profile)
}

// missing names the keys p lacks to connect. A profile on the shared app needs
// no client of its own.
func (c *Config) missing(p *climcp.ConfigProfile) []string {
	if p == nil {
		return []string{"client_id", "client_secret", "refresh_token"}
	}
	set := map[string]bool{"client_id": p.Values["client_id"] != ""}
	for _, k := range p.SecretsSet {
		set[k] = true
	}
	need := []string{"client_id", "client_secret", "refresh_token"}
	if root, entry, err := c.YAMLConfig.Entry(p.Name); err == nil {
		def := climcp.YAMLMapGet(root, "default")
		if usesBuiltin(entry) || (!ownsClient(entry) && usesBuiltin(def)) {
			need = []string{"refresh_token"}
		}
	}
	var out []string
	for _, k := range need {
		if !set[k] {
			out = append(out, k)
		}
	}
	return out
}
