// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for sshman-mcp
// on top of sshman's own config file (~/.config/sshman/config.json). Tunnels
// and hosts are exposed as list items; passwords live in the OS keychain under
// sshman's own key rule and are not part of this configuration.
package config

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

const (
	listTunnels = "tunnels"
	listHosts   = "hosts"
)

// listSpec describes one list: its schema and the JSON keys of a row.
type listSpec struct {
	key    string
	label  string
	fields []climcp.ConfigField
	// jsonArgs names the field stored as a JSON array rather than a string.
	jsonArgs string
}

var specs = []listSpec{
	{
		key:   listTunnels,
		label: "터널",
		fields: []climcp.ConfigField{
			{Key: "env", Label: "환경", Kind: "text", Help: "비우면 환경 없음. (환경, 이름)이 행을 가른다"},
			{Key: "name", Label: "이름", Kind: "text", Required: true},
			{Key: "command", Label: "실행 명령", Kind: "text", Required: true, Help: "예: ssh"},
			{Key: "args", Label: "인자", Kind: "text", Required: true, Multi: true, Help: `JSON 문자열 배열. 예: ["-N","-L","15432:db:5432","bastion"]`},
		},
		jsonArgs: "args",
	},
	{
		key:   listHosts,
		label: "호스트",
		fields: []climcp.ConfigField{
			{Key: "env", Label: "환경", Kind: "text", Help: "비우면 환경 없음. (환경, 이름)이 행을 가른다"},
			{Key: "name", Label: "이름", Kind: "text", Required: true},
			{Key: "hostname", Label: "호스트 주소", Kind: "text", Required: true},
			{Key: "user", Label: "사용자", Kind: "text", Required: true},
			{Key: "port", Label: "포트", Kind: "text", Required: true, Default: "22"},
			{Key: "proxy_jump", Label: "ProxyJump", Kind: "text"},
			{Key: "identity_file", Label: "키 파일", Kind: "file"},
		},
	},
}

func specOf(key string) (listSpec, bool) {
	for _, s := range specs {
		if s.key == key {
			return s, true
		}
	}
	return listSpec{}, false
}

// Adapter reads and writes sshman's config.json.
type Adapter struct {
	Bin  string
	Path string
	Now  func() time.Time
}

// New returns the `config` adapter. bin is the sshman executable used by
// `config verify`; path is config.json (empty means ~/.config/sshman/config.json).
func New(bin, path string) *Adapter { return &Adapter{Bin: bin, Path: path, Now: time.Now} }

func (a *Adapter) path() (string, error) {
	if a.Path != "" {
		return a.Path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 찾을 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".config", "sshman", "config.json"), nil
}

// Schema implements climcp.ConfigAdapter.
func (a *Adapter) Schema() climcp.ConfigSchema {
	s := climcp.ConfigSchema{Profiles: false, Fields: []climcp.ConfigField{}}
	for _, sp := range specs {
		s.Lists = append(s.Lists, climcp.ConfigList{Key: sp.key, Label: sp.label, Fields: sp.fields, AIWritable: false})
	}
	return s
}

type row = map[string]any

// doc is the parsed config.json: unknown top-level keys are kept verbatim.
type doc struct {
	top  map[string]json.RawMessage
	rows map[string][]row
}

func (a *Adapter) load() (*doc, []byte, error) {
	p, err := a.path()
	if err != nil {
		return nil, nil, err
	}
	d := &doc{top: map[string]json.RawMessage{}, rows: map[string][]row{}}
	raw, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return d, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", p, err)
	}
	if err := json.Unmarshal(raw, &d.top); err != nil {
		return nil, nil, &climcp.ConfigError{Code: "invalid", Message: "config.json을 해석할 수 없습니다: " + err.Error()}
	}
	for _, sp := range specs {
		if v, ok := d.top[sp.key]; ok {
			var rs []row
			if err := json.Unmarshal(v, &rs); err != nil {
				return nil, nil, &climcp.ConfigError{Code: "invalid", Message: sp.key + " 항목을 해석할 수 없습니다: " + err.Error()}
			}
			d.rows[sp.key] = rs
		}
	}
	return d, raw, nil
}

func str(r row, k string) string {
	if v, ok := r[k]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func rowID(r row) string {
	if e := str(r, "env"); e != "" {
		return e + "/" + str(r, "name")
	}
	return str(r, "name")
}

// values renders a stored row as the string map of the contract.
func values(sp listSpec, r row) map[string]string {
	out := map[string]string{}
	for _, f := range sp.fields {
		v, ok := r[f.Key]
		if !ok {
			continue
		}
		if f.Key == sp.jsonArgs {
			b, _ := json.Marshal(v)
			out[f.Key] = string(b)
			continue
		}
		if s, ok := v.(string); ok && s != "" {
			out[f.Key] = s
		}
	}
	return out
}

// Read implements climcp.ConfigAdapter. There are no secrets to include.
func (a *Adapter) Read(bool) (climcp.ConfigState, error) {
	d, _, err := a.load()
	if err != nil {
		return climcp.ConfigState{}, err
	}
	st := climcp.ConfigState{Profiles: []climcp.ConfigProfile{}, Lists: map[string][]climcp.ConfigRow{}}
	for _, sp := range specs {
		rows := []climcp.ConfigRow{}
		for _, r := range d.rows[sp.key] {
			rows = append(rows, climcp.ConfigRow{ID: rowID(r), Values: values(sp, r)})
		}
		st.Lists[sp.key] = rows
	}
	return st, nil
}

func invalid(format string, args ...any) error {
	return &climcp.ConfigError{Code: "invalid", Message: fmt.Sprintf(format, args...)}
}

// build turns the requested rows of one list into stored rows. A value key that
// is absent keeps the stored value of the row with the same id; "" removes it.
func build(sp listSpec, old []row, want []climcp.ConfigRow) ([]row, error) {
	byID := map[string]row{}
	for _, r := range old {
		byID[rowID(r)] = r
	}
	allowed := map[string]climcp.ConfigField{}
	for _, f := range sp.fields {
		allowed[f.Key] = f
	}
	seen := map[string]bool{}
	var out []row
	for _, w := range want {
		if len(w.Secrets) > 0 {
			return nil, invalid("%s: 비밀 칸이 없습니다 (비밀번호는 sshman 키체인이 소유합니다)", sp.key)
		}
		for k := range w.Values {
			if _, ok := allowed[k]; !ok {
				return nil, invalid("%s %q: 스키마에 없는 칸입니다: %s", sp.key, w.ID, k)
			}
		}
		prev, existed := byID[w.ID]
		r := row{}
		for k, v := range prev {
			r[k] = v
		}
		for _, f := range sp.fields {
			v, given := w.Values[f.Key]
			if !given {
				continue
			}
			if v == "" {
				delete(r, f.Key)
				continue
			}
			if f.Key == sp.jsonArgs {
				var arr []string
				if err := json.Unmarshal([]byte(v), &arr); err != nil {
					return nil, invalid("%s %q: %s는 JSON 문자열 배열이어야 합니다", sp.key, w.ID, f.Key)
				}
				r[f.Key] = arr
				continue
			}
			r[f.Key] = v
		}
		for _, f := range sp.fields {
			if f.Required && !existed {
				if _, ok := r[f.Key]; !ok {
					return nil, invalid("%s %q: 필수 칸이 비었습니다: %s", sp.key, w.ID, f.Key)
				}
			}
			if f.Required && existed {
				if _, ok := r[f.Key]; !ok {
					return nil, invalid("%s %q: 필수 칸은 지울 수 없습니다: %s", sp.key, w.ID, f.Key)
				}
			}
		}
		id := rowID(r)
		if seen[id] {
			return nil, invalid("%s: (환경, 이름)이 겹칩니다: %s", sp.key, id)
		}
		seen[id] = true
		out = append(out, r)
	}
	return out, nil
}

func canon(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// Apply implements climcp.ConfigAdapter. The lists in state replace the stored
// ones; lists the state does not mention are left alone.
func (a *Adapter) Apply(state climcp.ConfigState) (climcp.ConfigApplyResult, error) {
	if len(state.Profiles) > 0 {
		return climcp.ConfigApplyResult{}, invalid("sshman은 프로필이 없습니다")
	}
	for k := range state.Lists {
		if _, ok := specOf(k); !ok {
			return climcp.ConfigApplyResult{}, invalid("알 수 없는 목록: %s", k)
		}
	}
	d, raw, err := a.load()
	if err != nil {
		return climcp.ConfigApplyResult{}, err
	}
	changed := []string{}
	next := map[string][]row{}
	for _, sp := range specs {
		want, mentioned := state.Lists[sp.key]
		if !mentioned {
			continue
		}
		rows, err := build(sp, d.rows[sp.key], want)
		if err != nil {
			return climcp.ConfigApplyResult{}, err
		}
		next[sp.key] = rows
		changed = append(changed, diff(sp.key, d.rows[sp.key], rows)...)
	}
	if len(changed) == 0 {
		return climcp.ConfigApplyResult{Changed: []string{}}, nil
	}
	for k, rows := range next {
		if rows == nil {
			rows = []row{}
		}
		b, _ := json.Marshal(rows)
		d.top[k] = b
	}
	for _, sp := range specs {
		if _, ok := d.top[sp.key]; !ok {
			d.top[sp.key] = json.RawMessage("[]")
		}
	}
	out, err := marshalSorted(d.top)
	if err != nil {
		return climcp.ConfigApplyResult{}, err
	}
	p, _ := a.path()
	backup := ""
	if raw != nil {
		if backup, err = climcp.BackupFile(p, a.Now()); err != nil {
			return climcp.ConfigApplyResult{}, err
		}
	}
	if err := climcp.WriteFileAtomic(p, out); err != nil {
		return climcp.ConfigApplyResult{}, fmt.Errorf("설정 파일을 쓸 수 없습니다 (%s): %w", p, err)
	}
	sort.Strings(changed)
	return climcp.ConfigApplyResult{Changed: changed, Backup: backup}, nil
}

// diff names the rows that were added, removed or modified (never values).
func diff(list string, old, now []row) []string {
	om := map[string]row{}
	for _, r := range old {
		om[rowID(r)] = r
	}
	nm := map[string]row{}
	for _, r := range now {
		nm[rowID(r)] = r
	}
	var out []string
	for id, r := range nm {
		o, ok := om[id]
		if !ok || canon(o) != canon(r) {
			out = append(out, list+"."+id)
		}
	}
	for id := range om {
		if _, ok := nm[id]; !ok {
			out = append(out, list+"."+id)
		}
	}
	return out
}

func marshalSorted(top map[string]json.RawMessage) ([]byte, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, mustJSON(top), "", "  "); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func mustJSON(top map[string]json.RawMessage) []byte {
	keys := make([]string, 0, len(top))
	for k := range top {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, _ := json.Marshal(k)
		b.Write(kb)
		b.WriteByte(':')
		b.Write(top[k])
	}
	b.WriteByte('}')
	return []byte(b.String())
}

// Verify implements climcp.ConfigAdapter: sshman must be able to list tunnels.
func (a *Adapter) Verify(ctx context.Context, profile string) (climcp.ConfigVerifyResult, error) {
	if profile != "" {
		return climcp.ConfigVerifyResult{}, &climcp.ConfigError{Code: "usage", Message: "sshman은 프로필이 없습니다"}
	}
	if a.Bin == "" {
		return climcp.ConfigVerifyResult{OK: false, Message: "sshman 실행 파일을 찾을 수 없습니다"}, nil
	}
	data, err := climcp.Run(ctx, a.Bin, []string{"tunnel", "list"})
	if err != nil {
		return climcp.ConfigVerifyResult{OK: false, Message: err.Error()}, nil
	}
	detail := map[string]any{}
	var arr []json.RawMessage
	if json.Unmarshal(data, &arr) == nil {
		detail["tunnels"] = len(arr)
	}
	return climcp.ConfigVerifyResult{OK: true, Message: "sshman tunnel list 성공", Detail: detail}, nil
}
