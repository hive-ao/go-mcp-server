// @author Seok Kyun. Choi.
// @since 2026-12-10
// Package config implements the Hive `config` command contract for apple-mcp.
//
// apple-cli has no configuration file and no account key: Mail, Notes and
// Calendar are reached through the Mac's own permissions (Automation, Calendar,
// folder access). The configuration is therefore the single profile "default"
// with no fields and no secrets; `apply` accepts only that empty state and
// `verify` is the part that matters — it runs `apple-cli verify` and, when a
// permission is missing, answers ok:false with how to grant it.
package config

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

const profileName = "default"

// PermissionGuide explains how to grant the Mac permissions apple-cli needs.
// `config verify` returns it in the message when a check fails.
const PermissionGuide = `apple-cli에는 계정 키가 없다 — 인증은 맥의 권한이다. ` +
	`처음 쓸 때 macOS가 "'터미널'이(가) 'Mail'을(를) 제어하려고 합니다" 같은 허용 창을 앱마다 한 번 띄우니 허용을 누른다. ` +
	`거절했거나 창이 안 뜨면 시스템 설정 → 개인정보 보호 및 보안 → 자동화에서 apple-mcp를 실행한 앱(터미널·하이브)의 Mail·Notes·Calendar를 켠다. ` +
	`캘린더는 같은 설정의 '캘린더' 항목도 본다. 창을 다시 보려면 'tccutil reset AppleEvents'(캘린더는 'tccutil reset Calendar') 후 다시 실행한다. ` +
	`iCloud 드라이브는 '파일 및 폴더'(또는 '전체 디스크 접근') 권한이 필요할 수 있다.`

// Adapter is the ConfigAdapter of apple-mcp.
type Adapter struct {
	// Bin is the apple-cli executable `verify` runs; empty when it was not found.
	Bin string
}

// New returns the `config` adapter. bin is the apple-cli executable used by
// `config verify`.
func New(bin string) *Adapter { return &Adapter{Bin: bin} }

// Schema reports a configuration without fields: there is no account key to
// store, only Mac permissions.
func (a *Adapter) Schema() climcp.ConfigSchema {
	return climcp.ConfigSchema{Profiles: false, Fields: []climcp.ConfigField{}, Lists: []climcp.ConfigList{}, Auth: []climcp.ConfigAuth{}}
}

// Read returns the single empty profile "default".
func (a *Adapter) Read(includeSecrets bool) (climcp.ConfigState, error) {
	return emptyState(), nil
}

func emptyState() climcp.ConfigState {
	return climcp.ConfigState{Profiles: []climcp.ConfigProfile{{
		Name: profileName, Default: true,
		Values: map[string]string{}, SecretsSet: []string{},
	}}}
}

// Render validates st like Apply and returns no CLI configuration text —
// apple-cli reads none.
func (a *Adapter) Render(st climcp.ConfigState) ([]byte, error) {
	return []byte{}, validate(st)
}

// Apply accepts only the empty state: there is nothing to write. It changes
// nothing and writes no file.
func (a *Adapter) Apply(st climcp.ConfigState) (climcp.ConfigApplyResult, error) {
	if err := validate(st); err != nil {
		return climcp.ConfigApplyResult{}, err
	}
	return climcp.ConfigApplyResult{Changed: []string{}}, nil
}

func validate(st climcp.ConfigState) error {
	if len(st.Profiles) > 1 {
		return &climcp.ConfigError{Code: "invalid", Message: "apple-mcp는 프로필이 없다 — default 하나만 보낼 수 있다"}
	}
	for _, p := range st.Profiles {
		if p.Name != profileName {
			return &climcp.ConfigError{Code: "invalid", Message: "프로필 이름은 default여야 한다: " + p.Name}
		}
		for k := range p.Values {
			return &climcp.ConfigError{Code: "invalid", Message: "스키마에 없는 칸이다: " + k}
		}
		for k := range p.Secrets {
			return &climcp.ConfigError{Code: "invalid", Message: "스키마에 없는 칸이다(계정 키가 없다): " + k}
		}
	}
	if len(st.Lists) > 0 {
		return &climcp.ConfigError{Code: "invalid", Message: "목록 항목이 없다"}
	}
	return nil
}

// probeRow is one row of `apple-cli verify`: an app and whether the Mac
// permission for it is granted.
type probeRow struct {
	App    string `json:"app"`
	OK     bool   `json:"ok"`
	Status string `json:"status"`
	Hint   string `json:"hint"`
	Detail string `json:"detail"`
}

// Verify runs `apple-cli verify`, which touches Mail, Notes and Calendar once
// (macOS asks for permission on the first touch) and reads the iCloud Drive
// folder. It answers ok:false with PermissionGuide when any check fails, when
// apple-cli is missing, or when the machine is not a Mac. The command itself
// never fails: a failed check is a result, not an error.
func (a *Adapter) Verify(ctx context.Context, profile string) (climcp.ConfigVerifyResult, error) {
	if a.Bin == "" {
		return failed("apple-cli를 찾을 수 없습니다 (PATH 또는 APPLE_MCP_CLI_BIN). apple-cli는 맥 전용이다.", nil), nil
	}
	data, err := climcp.Run(ctx, a.Bin, []string{"verify"})
	if err != nil {
		return failed(err.Error(), nil), nil
	}
	var rows []probeRow
	if err := json.Unmarshal(data, &rows); err != nil {
		return failed("apple-cli verify 응답을 해석할 수 없습니다: "+err.Error(), nil), nil
	}
	detail := map[string]any{}
	var bad []string
	for _, r := range rows {
		detail[r.App] = r.Status
		if !r.OK {
			msg := r.App + ": " + r.Status
			if r.Hint != "" {
				msg += " — " + r.Hint
			}
			bad = append(bad, msg)
		}
	}
	if len(bad) > 0 {
		return failed(strings.Join(bad, "; "), detail), nil
	}
	if len(rows) == 0 {
		return failed("apple-cli verify가 검사 결과를 내지 않았습니다", detail), nil
	}
	return climcp.ConfigVerifyResult{OK: true, Message: fmt.Sprintf("맥 권한 확인됨 (%d개 항목)", len(rows)), Detail: detail}, nil
}

func failed(reason string, detail map[string]any) climcp.ConfigVerifyResult {
	return climcp.ConfigVerifyResult{OK: false, Message: reason + "\n" + PermissionGuide, Detail: detail}
}
