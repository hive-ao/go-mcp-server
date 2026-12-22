// @author Seok Kyun. Choi.
// @since 2026-12-10
// Package config implements the Hive `config` command contract for
// telegram-mcp on top of telegram-cli's own config file
// (~/.telegram-cli/config.yaml).
//
// A profile is one Telegram identity: a bot token (Bot API) and/or api id +
// api hash + login session (account API, MTProto). All four are secrets — the
// session string is equivalent to the account password — so Hive keeps them in
// its key store and `get` only reports which are set. The account's first
// login (phone, code, 2FA password) is interactive: a person runs
// `telegram-cli auth login` once in a terminal, then Hive imports the resulting
// session with `config export`.
package config

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// Guide tells how to fill the profile when `verify` finds nothing usable.
const Guide = `봇 토큰은 @BotFather가 준다. 계정 API는 https://my.telegram.org 의 API development tools에서 api id·api hash를 받아 넣은 뒤, ` +
	`터미널에서 'telegram-cli auth login'을 한 번 실행해(전화번호·코드·2단계 비밀번호) 만들어진 로그인 세션을 설정에 둔다. ` +
	`세션 문자열은 계정 비밀번호와 같다. 계정 API를 자동화에 쓰면 텔레그램이 계정을 제한할 수 있다.`

// Adapter is the ConfigAdapter of telegram-mcp: the YAML adapter plus a
// `verify` that understands the two ways a profile can be configured.
type Adapter struct {
	*climcp.YAMLConfig
}

// New returns the `config` adapter. bin is the telegram-cli executable used by
// `config verify`; path is the config file (empty means the CLI's default).
func New(bin, path string) *Adapter {
	return &Adapter{YAMLConfig: &climcp.YAMLConfig{
		HomeRel:      ".telegram-cli/config.yaml",
		Layout:       climcp.LayoutDefaultFallback,
		DefaultKey:   "profile",
		Bin:          bin,
		VerifyArgs:   []string{"bot", "me"},
		Path:         path,
		ExplicitPath: path != "",
		Auth: []climcp.ConfigAuth{
			{Method: climcp.AuthKey, Label: "봇 토큰", Fields: []string{"bot_token"}, Ready: true},
			{Method: climcp.AuthKey, ID: "account", Label: "계정 API", Fields: []string{"api_id", "api_hash", "session"}, Ready: true},
		},
		Fields: []climcp.YAMLField{
			{ConfigField: climcp.ConfigField{Key: "bot_token", Label: "봇 토큰", Kind: "secret", Help: "봇 API — @BotFather가 준 토큰. 계정 API만 쓰면 비워 둔다"}},
			{ConfigField: climcp.ConfigField{Key: "api_id", Label: "계정 API id", Kind: "secret", Help: "계정 API(MTProto) — my.telegram.org의 API development tools가 준 숫자"}, Int: true},
			{ConfigField: climcp.ConfigField{Key: "api_hash", Label: "계정 API hash", Kind: "secret", Help: "계정 API — api id와 짝인 문자열"}},
			{ConfigField: climcp.ConfigField{Key: "session", Label: "로그인 세션", Kind: "secret", Help: "'telegram-cli auth login'이 만든 로그인 세션 문자열 — 계정 비밀번호와 같다. 사람이 터미널에서 한 번 로그인해 만든다"}},
		},
	}}
}

// status is the data of `telegram-cli auth status`.
type status struct {
	BotToken bool `json:"bot_token"`
	APIID    bool `json:"api_id"`
	APIHash  bool `json:"api_hash"`
	Session  bool `json:"session"`
	LoggedIn bool `json:"logged_in"`
	User     any  `json:"user,omitempty"`
}

// Verify asks the CLI what the profile holds (`auth status`), checks the bot
// token with `bot me` and the account session with the logged_in flag. It
// answers ok:false with Guide when nothing usable is configured, and never
// fails: a connection problem is a result, not an error.
func (a *Adapter) Verify(ctx context.Context, profile string) (climcp.ConfigVerifyResult, error) {
	if a.Bin == "" {
		return failed("telegram-cli를 찾을 수 없습니다 (PATH 또는 TELEGRAM_MCP_CLI_BIN)", nil), nil
	}
	var base []string
	if a.ExplicitPath {
		base = append(base, "--config", a.Path)
	}
	if profile != "" {
		base = append(base, "--profile", profile)
	}
	data, err := climcp.Run(ctx, a.Bin, append(append([]string{}, base...), "auth", "status"))
	if err != nil {
		return failed(err.Error(), nil), nil
	}
	var st status
	if err := json.Unmarshal(data, &st); err != nil {
		return failed("telegram-cli auth status 응답을 해석할 수 없습니다: "+err.Error(), nil), nil
	}
	account := st.APIID && st.APIHash && st.Session
	detail := map[string]any{"bot_token": st.BotToken, "api_id": st.APIID, "api_hash": st.APIHash, "session": st.Session}
	partial := st.APIID || st.APIHash || st.Session
	if !st.BotToken && !account {
		if partial {
			return failed("계정 API는 api id·api hash·로그인 세션이 모두 있어야 합니다", detail), nil
		}
		return failed("봇 토큰도, 계정 API(api id·api hash·로그인 세션)도 설정돼 있지 않습니다", detail), nil
	}

	var ok, bad []string
	if st.BotToken {
		if _, err := climcp.Run(ctx, a.Bin, append(append([]string{}, base...), "bot", "me")); err != nil {
			bad = append(bad, "봇 토큰: "+err.Error())
		} else {
			ok = append(ok, "봇 연결됨")
		}
	}
	if account {
		if st.LoggedIn {
			ok = append(ok, "계정 로그인됨")
			if st.User != nil {
				detail["user"] = st.User
			}
		} else {
			bad = append(bad, "계정 로그인 세션이 없거나 만료됐습니다 — 터미널에서 'telegram-cli auth login'")
		}
	} else if partial {
		bad = append(bad, "계정 API는 api id·api hash·로그인 세션이 모두 있어야 합니다")
	}
	if len(bad) > 0 {
		return failed(strings.Join(bad, "; "), detail), nil
	}
	return climcp.ConfigVerifyResult{OK: true, Message: strings.Join(ok, ", "), Detail: detail}, nil
}

func failed(reason string, detail map[string]any) climcp.ConfigVerifyResult {
	return climcp.ConfigVerifyResult{OK: false, Message: reason + "\n" + Guide, Detail: detail}
}
