// @author Seok Kyun. Choi.
// @since 2026-11-05
// Package config implements the Hive `config` command contract for
// dooray-mcp on top of dooray-cli's own config file
// (~/.config/dooray-cli/config.yaml).
package config

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"gopkg.in/yaml.v3"
)

const (
	defaultAPIHost = "https://api.dooray.com"
	defaultProfile = "default"
)

// Adapter reads and writes dooray-cli's config file. Bin is the dooray-cli
// executable used by Verify.
type Adapter struct {
	// Path is the config file. Empty means ~/.config/dooray-cli/config.yaml.
	Path string
	// ExplicitPath is true when Path was given by the user, so Verify hands
	// the same file to dooray-cli through --config.
	ExplicitPath bool
	Bin          string
	// Now returns the time stamped on backups; nil means time.Now.
	Now func() time.Time
}

// DefaultPath returns ~/.config/dooray-cli/config.yaml.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "dooray-cli", "config.yaml"), nil
}

func (a *Adapter) path() (string, error) {
	if a.Path != "" {
		return a.Path, nil
	}
	return DefaultPath()
}

// Schema implements climcp.ConfigAdapter.
func (a *Adapter) Schema() climcp.ConfigSchema {
	return climcp.ConfigSchema{
		Profiles: true,
		Auth:     []climcp.ConfigAuth{climcp.KeyAuth("token", "admin_token")},
		Fields: []climcp.ConfigField{
			{Key: "host", Label: "API 주소", Kind: "text", Required: true, Default: defaultAPIHost, Help: "Dooray API 호스트"},
			{Key: "web", Label: "웹 주소", Kind: "text", Help: "웹 UI 베이스 URL. 설정하면 등록·수정 뒤 링크를 출력한다"},
			{Key: "token", Label: "API 토큰", Kind: "secret", Required: true, Help: "형식 회사ID:토큰"},
			{Key: "admin_token", Label: "Admin 토큰", Kind: "secret", Help: "회사(토큰의 회사ID)당 하나. member list·organization list에만 필요"},
		},
	}
}

// snapshot is the semantic content of the config file this adapter manages.
type snapshot struct {
	order    []string
	profiles map[string]*profile
	def      string
	admins   map[string]string // tenant -> admin token
}

type profile struct{ host, web, token string }

func newSnapshot() *snapshot {
	return &snapshot{profiles: map[string]*profile{}, admins: map[string]string{}}
}

func tenantOf(token string) string {
	i := strings.Index(token, ":")
	if i < 0 {
		return ""
	}
	return strings.TrimSpace(token[:i])
}

// adminFor returns the admin token of the tenant of token, matching the
// tenant case-insensitively like dooray-cli does.
func (s *snapshot) adminFor(token string) string {
	t := tenantOf(token)
	if t == "" {
		return ""
	}
	if v, ok := s.admins[t]; ok {
		return v
	}
	for k, v := range s.admins {
		if strings.EqualFold(k, t) {
			return v
		}
	}
	return ""
}

// load parses the config file into a yaml node tree with the legacy single
// account layout already moved into profiles. legacy reports that move.
func load(path string) (doc *yaml.Node, root *yaml.Node, legacy bool, err error) {
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, nil, false, fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}
	doc = &yaml.Node{}
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := yaml.Unmarshal(raw, doc); err != nil {
			return nil, nil, false, &climcp.ConfigError{Code: "parse", Message: fmt.Sprintf("설정 파일을 해석할 수 없습니다 (%s): %v", path, err)}
		}
	}
	if doc.Kind == 0 {
		doc.Kind = yaml.DocumentNode
		doc.Content = []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, nil, false, &climcp.ConfigError{Code: "parse", Message: "설정 파일의 최상위가 맵이 아닙니다"}
	}
	root = doc.Content[0]
	if p := mapGet(root, "profiles"); p == nil || len(p.Content) == 0 {
		if d := mapGet(root, "dooray"); d != nil && d.Kind == yaml.MappingNode &&
			(scalarOf(d, "host") != "" || scalarOf(d, "token") != "") {
			migrateLegacy(root)
			legacy = true
		}
	}
	return doc, root, legacy, nil
}

// readSnapshot extracts the managed content from a normalized tree.
func readSnapshot(root *yaml.Node) *snapshot {
	s := newSnapshot()
	if p := mapGet(root, "profiles"); p != nil && p.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(p.Content); i += 2 {
			name, n := p.Content[i].Value, p.Content[i+1]
			if n.Kind != yaml.MappingNode {
				continue
			}
			s.order = append(s.order, name)
			s.profiles[name] = &profile{host: scalarOf(n, "host"), web: scalarOf(n, "web"), token: scalarOf(n, "token")}
		}
	}
	if ad := mapGet(root, "admins"); ad != nil && ad.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(ad.Content); i += 2 {
			if tok := scalarOf(ad.Content[i+1], "adminToken"); tok != "" {
				s.admins[ad.Content[i].Value] = tok
			}
		}
	}
	// The profile's own adminToken is the old layout; it counts when the
	// tenant has no admins entry.
	if p := mapGet(root, "profiles"); p != nil && p.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(p.Content); i += 2 {
			own := scalarOf(p.Content[i+1], "adminToken")
			pr := s.profiles[p.Content[i].Value]
			if own != "" && pr != nil && s.adminFor(pr.token) == "" {
				if t := tenantOf(pr.token); t != "" {
					s.admins[t] = own
				}
			}
		}
	}
	s.def = scalarOf(mapGet(root, "default"), "profile")
	if s.def == "" {
		s.def = scalarOf(mapGet(root, "dooray"), "profile")
	}
	if s.def == "" {
		s.def = defaultProfile
	}
	return s
}

// Read implements climcp.ConfigAdapter.
func (a *Adapter) Read(includeSecrets bool) (climcp.ConfigState, error) {
	path, err := a.path()
	if err != nil {
		return climcp.ConfigState{}, err
	}
	_, root, _, err := load(path)
	if err != nil {
		return climcp.ConfigState{}, err
	}
	s := readSnapshot(root)
	st := climcp.ConfigState{Profiles: []climcp.ConfigProfile{}}
	for _, name := range s.order {
		p := s.profiles[name]
		cp := climcp.ConfigProfile{
			Name:       name,
			Default:    name == s.def,
			Values:     map[string]string{"host": p.host, "web": p.web},
			SecretsSet: []string{},
		}
		secrets := map[string]string{}
		if p.token != "" {
			cp.SecretsSet = append(cp.SecretsSet, "token")
			secrets["token"] = p.token
		}
		if admin := s.adminFor(p.token); admin != "" {
			cp.SecretsSet = append(cp.SecretsSet, "admin_token")
			secrets["admin_token"] = admin
		}
		if includeSecrets {
			cp.Secrets = secrets
		}
		st.Profiles = append(st.Profiles, cp)
	}
	return st, nil
}

// desired merges the incoming state over the current snapshot.
func desired(cur *snapshot, st climcp.ConfigState) (*snapshot, error) {
	d := newSnapshot()
	for k, v := range cur.admins {
		d.admins[k] = v
	}
	adminSet := map[string]string{} // tenant -> token sent by a profile
	adminClear := map[string]bool{} // tenant -> a profile sent an empty one
	defName := ""
	for _, in := range st.Profiles {
		old := cur.profiles[in.Name]
		p := &profile{}
		if old != nil {
			*p = *old
		}
		if v, ok := in.Values["host"]; ok {
			p.host = strings.TrimSpace(v)
		}
		if p.host == "" {
			p.host = defaultAPIHost
		}
		if v, ok := in.Values["web"]; ok {
			p.web = strings.TrimSpace(v)
		}
		if v, ok := in.Secrets["token"]; ok {
			p.token = strings.TrimSpace(v)
		}
		if p.token == "" {
			return nil, &climcp.ConfigError{Code: "invalid", Message: fmt.Sprintf("프로필 %q에 token이 필요합니다 (새 프로필이거나 기존 값이 없습니다)", in.Name)}
		}
		if v, ok := in.Secrets["admin_token"]; ok {
			if err := collectAdmin(in.Name, p.token, strings.TrimSpace(v), adminSet, adminClear); err != nil {
				return nil, err
			}
		}
		d.order = append(d.order, in.Name)
		d.profiles[in.Name] = p
		if in.Default {
			defName = in.Name
		}
	}
	for t, v := range adminSet {
		for k := range d.admins {
			if strings.EqualFold(k, t) {
				delete(d.admins, k)
			}
		}
		d.admins[t] = v
	}
	for t := range adminClear {
		if _, set := adminSet[t]; set {
			continue
		}
		for k := range d.admins {
			if strings.EqualFold(k, t) {
				delete(d.admins, k)
			}
		}
	}
	switch {
	case defName != "":
		d.def = defName
	case d.profiles[cur.def] != nil:
		d.def = cur.def
	case len(d.order) > 0:
		d.def = d.order[0]
	default:
		d.def = cur.def
	}
	return d, nil
}

// diff names what differs between two snapshots; it never includes values.
func diff(cur, d *snapshot) []string {
	var out []string
	for _, name := range d.order {
		n, o := d.profiles[name], cur.profiles[name]
		if o == nil {
			out = append(out, "profiles."+name)
			continue
		}
		for _, f := range [][3]string{{"host", o.host, n.host}, {"web", o.web, n.web}, {"token", o.token, n.token}} {
			if f[1] != f[2] {
				out = append(out, "profiles."+name+"."+f[0])
			}
		}
		if cur.adminFor(o.token) != d.adminFor(n.token) {
			out = append(out, "profiles."+name+".admin_token")
		}
	}
	for _, name := range cur.order {
		if d.profiles[name] == nil {
			out = append(out, "profiles."+name+" (삭제)")
		}
	}
	if cur.def != d.def && len(d.order) > 0 {
		out = append(out, "default.profile")
	}
	var tenants []string
	for t := range cur.admins {
		tenants = append(tenants, t)
	}
	for t := range d.admins {
		if _, ok := cur.admins[t]; !ok {
			tenants = append(tenants, t)
		}
	}
	sort.Strings(tenants)
	for _, t := range tenants {
		if cur.admins[t] != d.admins[t] {
			out = append(out, "admins."+t)
		}
	}
	return out
}

// Apply implements climcp.ConfigAdapter.
func (a *Adapter) Apply(st climcp.ConfigState) (climcp.ConfigApplyResult, error) {
	res := climcp.ConfigApplyResult{Changed: []string{}}
	path, err := a.path()
	if err != nil {
		return res, err
	}
	doc, root, legacy, err := load(path)
	if err != nil {
		return res, err
	}
	cur := readSnapshot(root)
	d, err := desired(cur, st)
	if err != nil {
		return res, err
	}
	changed := diff(cur, d)
	if legacy {
		changed = append([]string{"profiles (옛 단일 계정 옮김)"}, changed...)
	}
	if len(changed) == 0 {
		return res, nil
	}
	write(root, cur, d)

	out, err := encodeYAML(doc)
	if err != nil {
		return res, err
	}

	now := time.Now
	if a.Now != nil {
		now = a.Now
	}
	if res.Backup, err = climcp.BackupFile(path, now()); err != nil {
		return res, err
	}
	if err := climcp.WriteFileAtomic(path, out); err != nil {
		return res, fmt.Errorf("설정 파일을 쓸 수 없습니다 (%s): %w", path, err)
	}
	res.Changed = changed
	return res, nil
}

// Render implements climcp.ConfigRenderer: the YAML Apply would write into an
// empty file for st. It reads and writes no file.
func (a *Adapter) Render(st climcp.ConfigState) ([]byte, error) {
	doc := &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}}
	root := doc.Content[0]
	cur := readSnapshot(root)
	d, err := desired(cur, st)
	if err != nil {
		return nil, err
	}
	write(root, cur, d)
	return encodeYAML(doc)
}

func encodeYAML(doc *yaml.Node) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("설정을 직렬화할 수 없습니다: %w", err)
	}
	_ = enc.Close()
	return buf.Bytes(), nil
}

// write edits the node tree so it matches d, leaving every key outside the
// managed ones (and comments) in place.
func write(root *yaml.Node, cur, d *snapshot) {
	profiles := mapEnsure(root, "profiles")
	for _, name := range cur.order {
		if d.profiles[name] == nil {
			mapDel(profiles, name)
		}
	}
	for _, name := range d.order {
		p := d.profiles[name]
		n := mapEnsure(profiles, name)
		mapSet(n, "host", p.host)
		mapSet(n, "token", p.token)
		if p.web != "" {
			mapSet(n, "web", p.web)
		} else {
			mapDel(n, "web")
		}
		// The per-profile Admin copy is the old layout; admins.<tenant> owns it.
		mapDel(n, "adminToken")
		mapDel(n, "adminHost")
	}

	if len(d.admins) > 0 || mapGet(root, "admins") != nil {
		admins := mapEnsure(root, "admins")
		for i := 0; i+1 < len(admins.Content); {
			t := admins.Content[i].Value
			if _, ok := d.admins[t]; !ok && cur.admins[t] != "" {
				mapDel(admins, t)
				continue
			}
			i += 2
		}
		var tenants []string
		for t := range d.admins {
			tenants = append(tenants, t)
		}
		sort.Strings(tenants)
		for _, t := range tenants {
			mapSet(mapEnsure(admins, t), "adminToken", d.admins[t])
		}
		if len(admins.Content) == 0 {
			mapDel(root, "admins")
		}
	}

	if len(d.order) > 0 {
		mapSet(mapEnsure(root, "default"), "profile", d.def)
	}
}

// Verify implements climcp.ConfigAdapter by running `dooray-cli member me`.
func (a *Adapter) Verify(ctx context.Context, profileName string) (climcp.ConfigVerifyResult, error) {
	if a.Bin == "" {
		return climcp.ConfigVerifyResult{}, errors.New("dooray-cli 실행 파일을 알 수 없습니다")
	}
	var args []string
	if a.ExplicitPath {
		path, err := a.path()
		if err != nil {
			return climcp.ConfigVerifyResult{}, err
		}
		args = append(args, "--config", path)
	}
	if profileName != "" {
		args = append(args, "--profile", profileName)
	}
	args = append(args, "member", "me")
	data, err := climcp.Run(ctx, a.Bin, args)
	if err != nil {
		return climcp.ConfigVerifyResult{OK: false, Message: err.Error()}, nil
	}
	res := climcp.ConfigVerifyResult{OK: true, Message: "연결됨"}
	var m map[string]any
	if json.Unmarshal(data, &m) == nil {
		detail := map[string]any{}
		for _, k := range []string{"name", "id", "userCode"} {
			if v, ok := m[k]; ok {
				detail[k] = v
			}
		}
		if len(detail) > 0 {
			res.Detail = detail
		}
	}
	return res, nil
}

// collectAdmin records the admin_token a profile sent: a value goes to set,
// an empty value to clear. Both are keyed by the tenant of the API token.
func collectAdmin(name, apiToken, v string, set map[string]string, clear map[string]bool) error {
	t := tenantOf(apiToken)
	if t == "" {
		t = tenantOf(v)
	}
	if t == "" {
		if v == "" {
			return nil
		}
		return &climcp.ConfigError{Code: "invalid", Message: fmt.Sprintf("프로필 %q: 회사(테넌트)를 알 수 없습니다 — API 토큰이 \"회사ID:토큰\" 형식이어야 admin_token을 둘 수 있습니다", name)}
	}
	if v == "" {
		clear[t] = true
		return nil
	}
	if at := tenantOf(v); at != "" && !strings.EqualFold(at, t) {
		return &climcp.ConfigError{Code: "invalid", Message: fmt.Sprintf("프로필 %q: API 토큰의 회사(%q)와 Admin 토큰의 회사(%q)가 다릅니다", name, t, at)}
	}
	if prev, ok := set[t]; ok && prev != v {
		return &climcp.ConfigError{Code: "invalid", Message: fmt.Sprintf("회사 %q의 프로필들이 서로 다른 admin_token을 보냈습니다 — 회사당 하나입니다", t)}
	}
	set[t] = v
	return nil
}
