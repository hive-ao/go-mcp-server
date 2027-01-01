// @author Seok Kyun. Choi.
// @since 2026-12-10
// Package config implements the Hive `config` command contract for google-mcp
// on top of google-cli's own config file (.google-cli/config.yaml in the home
// directory).
//
// Each profile is one Google account and connects in one of three ways: a
// Google login through Hive Cloud (no key, no client), a login with the user's
// own OAuth client, or keys (client and refresh token) entered by hand. The
// refresh token a login obtains is kept by google-cli; `config export` puts it
// into the profile so Hive can store it.
package config

import (
	"context"
	"encoding/json"
	"net/mail"
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// SignInGuide explains how to connect an account. `config verify` returns it
// when a value is missing.
const SignInGuide = "로그인: 'google-cli auth login --profile <이름>' 뒤 설정을 내보내면 토큰이 실린다 — 클라이언트 없이 구글 로그인이 되고, 받을 서비스는 권한 칸으로 고른다. " +
	"내 클라이언트를 쓰거나 킵이 필요하면 구글 클라우드 콘솔에서 쓸 API를 켜고 '데스크톱 앱' OAuth 클라이언트를 만들어 " +
	"client_id·client_secret을 설정에 넣은 뒤 로그인한다. 직접 넣으려면 'google-cli auth login --print-refresh-token'의 토큰을 refresh_token에 넣는다. " +
	"챗·킵 API는 워크스페이스(회사·학교) 계정에서만 되는 것으로 알려져 있다."

// services are the products with a consent level of their own, with the label
// of the field.
var services = []struct{ name, label string }{
	{"gmail", "지메일 범위"}, {"calendar", "캘린더 범위"}, {"drive", "드라이브 범위"}, {"chat", "챗 범위"}, {"keep", "킵 범위"},
	{"docs", "문서 범위"}, {"sheets", "스프레드시트 범위"}, {"slides", "프레젠테이션 범위"}, {"tasks", "할일 범위"},
	{"contacts", "연락처 범위"}, {"forms", "설문지 범위"}, {"meet", "미트 범위"}, {"searchconsole", "서치콘솔 범위"},
	{"ads", "광고 범위"},
}

// scopeField is one product's consent level, stored as default.scopes.<service>.
func scopeField(service, label string, levels ...string) climcp.YAMLField {
	help := "로그인에서 받을 수준 — 비우면 구글 로그인은 고른 서비스만 받는다(하나도 안 고르면 캘린더만). 바꾸면 다시 로그인한다"
	if service == "keep" {
		help = "내 클라이언트 로그인에서만 고를 수 있다(워크스페이스 관리자 전용). 바꾸면 다시 로그인한다"
	}
	if service == "ads" {
		help = "구글은 광고 권한을 읽기·쓰기로 나누지 않지만 하이브는 조회만 한다. 고르지 않으면 받지 않는다. 바꾸면 다시 로그인한다"
	}
	return climcp.YAMLField{
		ConfigField: climcp.ConfigField{Key: "scope_" + service, Label: label, Kind: "choice", Choices: levels, Help: help},
		YAMLKey:     service, Section: "default.scopes", ProfileSection: "scopes",
	}
}

// Config is the ConfigAdapter for google-cli: the Hive Cloud login adapter and a
// `verify` that explains a missing key instead of failing in the CLI.
type Config struct {
	*climcp.HiveLogin
}

// New returns the `config` adapter. bin is the google-cli executable (it may
// be empty: the login is then not ready, export has only the file's tokens and
// verify fails); path is the config file (empty means the CLI's default).
func New(bin, path string) *Config {
	var args []string
	if path != "" {
		args = []string{"--config", path}
	}
	y := &climcp.YAMLConfig{
		HomeRel:      ".google-cli/config.yaml",
		Layout:       climcp.LayoutDefaultFallback,
		DefaultKey:   "profile",
		AliasDefault: true,
		Bin:          bin,
		VerifyArgs:   []string{"auth", "status", "--verify"},
		DetailKeys:   []string{},
		Email:        accountEmail,
		Path:         path,
		ExplicitPath: path != "",
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "client_id", Label: "클라이언트 ID", Kind: "text", Required: true, Help: "내 구글 클라우드 프로젝트의 OAuth 클라이언트(데스크톱 앱) ID — 예: 1234-abc.apps.googleusercontent.com. 비우면 구글 로그인"}},
			{ConfigField: climcp.ConfigField{Key: "client_secret", Label: "클라이언트 시크릿", Kind: "secret", Required: true, Help: "그 OAuth 클라이언트의 secret (GOCSPX-…)"}},
			{ConfigField: climcp.ConfigField{Key: "refresh_token", Label: "리프레시 토큰", Kind: "secret", Required: true, Help: "로그인이 채운다. 직접 넣으려면 google-cli auth login --print-refresh-token으로 받은 토큰"}},
		},
	}
	var names []string
	for _, s := range services {
		levels := []string{"readonly", "write"}
		switch s.name {
		case "gmail":
			levels = []string{"readonly", "compose", "modify", "write"}
		case "drive":
			levels = []string{"readonly", "file", "write"}
		case "ads":
			levels = []string{"readonly"}
		}
		y.Fields = append(y.Fields, scopeField(s.name, s.label, levels...))
		names = append(names, s.name)
	}
	return &Config{climcp.NewHiveLogin(y, climcp.HiveLoginOptions{
		Args:          args,
		ClientKeys:    []string{"client_id", "client_secret"},
		ScopeServices: names,
		Others: []climcp.ConfigAuth{
			{Method: climcp.AuthLogin, ID: "own", Label: "내 클라이언트로 로그인", Fields: []string{"client_id", "client_secret"}, Ready: true},
			{Method: climcp.AuthKey, Label: "직접 만든 키", Fields: []string{"client_id", "client_secret", "refresh_token"}, Ready: true},
		},
	})}
}

// emailSources are the read commands that name the account, in the order tried:
// a connection may allow any one of the three services (calendar alone when no
// scope was chosen).
var emailSources = []struct {
	args []string
	pick func(data []byte) string
}{
	{[]string{"gmail", "profile"}, func(data []byte) string {
		var v struct {
			EmailAddress string `json:"emailAddress"`
		}
		_ = json.Unmarshal(data, &v)
		return v.EmailAddress
	}},
	{[]string{"calendar", "list"}, func(data []byte) string {
		var v struct {
			Calendars []struct {
				ID      string `json:"id"`
				Primary bool   `json:"primary"`
			} `json:"calendars"`
		}
		_ = json.Unmarshal(data, &v)
		for _, c := range v.Calendars {
			if c.Primary {
				return c.ID
			}
		}
		return ""
	}},
	{[]string{"drive", "about"}, func(data []byte) string {
		var v struct {
			User struct {
				EmailAddress string `json:"emailAddress"`
			} `json:"user"`
		}
		_ = json.Unmarshal(data, &v)
		return v.User.EmailAddress
	}},
}

// accountEmail is the email of the connected account, or "" when no command
// gives a bare address before ctx ends.
func accountEmail(ctx context.Context, run climcp.CLIRunner) string {
	for _, s := range emailSources {
		if ctx.Err() != nil {
			break
		}
		data, err := run(ctx, s.args...)
		if err != nil {
			continue
		}
		email := s.pick(data)
		if a, err := mail.ParseAddress(email); err == nil && a.Address == email {
			return email
		}
	}
	return ""
}

// Verify implements climcp.ConfigAdapter for one profile. A missing client or
// token is ok=false with SignInGuide; otherwise google-cli exchanges the
// refresh token for an access token (`auth status --verify`) and a refusal
// shows up as ok=false.
func (c *Config) Verify(ctx context.Context, profile string) (climcp.ConfigVerifyResult, error) {
	st, err := c.YAMLConfig.Read(true)
	if err != nil {
		return c.HiveLogin.Verify(ctx, profile)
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
	return c.HiveLogin.Verify(ctx, profile)
}

// missing names the keys p lacks to connect. A profile on the Google login
// needs no client of its own.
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
		// Without any client the CLI signs in through Hive Cloud.
		if climcp.UsesHiveLogin(entry) || (!climcp.OwnsClient(entry) && (climcp.UsesHiveLogin(def) || !climcp.OwnsClient(def))) {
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
