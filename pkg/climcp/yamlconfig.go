// @author Seok Kyun. Choi.
// @since 2026-11-05
package climcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// YAMLLayout says where the profiles of an original CLI's YAML file live.
type YAMLLayout int

const (
	// LayoutDefaultFallback: profiles.<name> holds the profiles, and the
	// profile "default" is read from the profile fields of the default
	// section while profiles.default is absent (github, gitlab, grafana, slack,
	// kafka, ga4). The default section also names the default profile through
	// YAMLConfig.DefaultKey.
	LayoutDefaultFallback YAMLLayout = iota
	// LayoutProfilesOnly: only profiles.<name> holds profiles (aws, cloudflare).
	LayoutProfilesOnly
	// LayoutDefaultSection: the profile "default" is always the default
	// section; other profiles are profiles.<name> (sonar). The default profile
	// is always "default".
	LayoutDefaultSection
	// LayoutFlat: no profiles. The fields are keys of the default section
	// (youtube); the configuration is reported as the single profile "default".
	LayoutFlat
	// LayoutRoot: no profiles, like LayoutFlat, but the fields are keys of the
	// document root instead of a `default:` section (brave). The configuration
	// is reported as the single profile "default".
	LayoutRoot
)

// YAMLField is one field of a YAML-backed configuration. YAMLKey is the key in
// the original file (Key when empty). List fields are YAML sequences of
// strings that the contract carries as one comma-separated text.
type YAMLField struct {
	ConfigField
	YAMLKey string
	List    bool
	// Int marks a field the original CLI reads as a YAML integer: the value
	// must parse as an integer and is written as a number, not a string.
	Int bool
	// Float marks a field the original CLI reads as a YAML float (a
	// coordinate): the value must parse as a number and is written as one.
	Float bool
	// Section names the mapping that holds the key of the profile "default"
	// kept at the top of the file, when that is not the default section
	// (m365-cli keeps auth.refresh_token under "auth"). It is a path from the
	// document root; a dot walks into nested mappings ("default.scopes" for
	// google-cli's default.scopes.gmail).
	Section string
	// ProfileSection is Section for a profile kept under profiles.<name>: a
	// path from that mapping, empty when the key sits directly in it.
	ProfileSection string
}

// place returns where the field of one profile lives: the mapping to start
// from and the dotted path below it (empty for the mapping itself). base is the
// profile's own mapping; inSection is true for the profile "default" kept at the
// top of the file.
func (f YAMLField) place(root, base *yaml.Node, inSection bool) (*yaml.Node, string) {
	if !inSection {
		return base, f.ProfileSection
	}
	if f.Section != "" {
		return root, f.Section
	}
	return base, ""
}

func (f YAMLField) yamlKey() string {
	if f.YAMLKey != "" {
		return f.YAMLKey
	}
	return f.Key
}

// YAMLConfig is a ConfigAdapter for an original CLI whose configuration is a
// YAML file with profiles. The file is edited as a yaml.v3 node tree, so keys
// outside Fields and comments survive an apply. A service builds one value
// and hands it to RunConfig.
type YAMLConfig struct {
	// HomeRel is the default config path relative to the home directory
	// (for example ".grafana-cli/config.yaml").
	HomeRel string
	Layout  YAMLLayout
	Fields  []YAMLField
	// DefaultKey is the key of the default section that names the default
	// profile ("profile"). Empty when the default profile is fixed
	// (LayoutDefaultSection, LayoutFlat, LayoutRoot).
	DefaultKey string
	// Auth is what Schema reports as the ways of connecting. A ready login
	// method also lets a profile be saved without the required account fields
	// that method does not ask for.
	Auth []ConfigAuth

	// The hooks below cover what an original CLI reads besides Fields. All are
	// optional; root is the document root, entry the mapping of one profile.

	// Declared keeps the profile "default" of the default section listed even
	// when none of its fields has a value.
	Declared func(root, entry *yaml.Node) bool
	// Fill adds to the values of a profiles.<name> entry those the CLI takes
	// from elsewhere in the file. An apply that sends them back unchanged
	// writes nothing for them.
	Fill func(root, entry *yaml.Node, values map[string]string)
	// Finish runs for each profile after the fields of all profiles are
	// written. old is nil for a new profile; now is nil for the profile
	// "default" removed from the default section.
	Finish func(root, entry *yaml.Node, named bool, old, now map[string]string)
	// AliasDefault says the default key may name a profile without an entry
	// that the CLI serves with the default section: the profile "default" then
	// stands for it and the key is left as it is.
	AliasDefault bool
	// Covered says a profile with these values may leave the required field
	// key empty.
	Covered func(values map[string]string, key string) bool

	// Bin is the original CLI used by Verify and VerifyArgs the arguments of
	// its lightest read command. DetailKeys are the keys of the command's
	// object result copied into the verify detail.
	Bin        string
	VerifyArgs []string
	DetailKeys []string
	// Email asks the CLI whose account a verified profile is; Verify puts the
	// answer into detail.email ("" leaves it out). run calls Bin with the same
	// --config and --profile as the check. Optional.
	Email func(ctx context.Context, run CLIRunner) string

	// Path is the config file; empty means ~/<HomeRel>. ExplicitPath is true
	// when the user gave it, so Verify hands the same file to the CLI.
	Path         string
	ExplicitPath bool
	// Now stamps backups; nil means time.Now.
	Now func() time.Time
}

// CLIRunner runs one command of an original CLI and returns its data.
type CLIRunner func(ctx context.Context, args ...string) (json.RawMessage, error)

const yamlDefaultProfile = "default"

// Time limits of the email lookup. Hive gives up on the whole `config verify`
// after 20 seconds, so the lookup also ends emailDeadline after the check began.
const (
	emailTimeout  = 6 * time.Second
	emailCommand  = 3 * time.Second
	emailDeadline = 15 * time.Second
)

type yamlProfile map[string]string

type yamlSnap struct {
	order    []string
	profiles map[string]yamlProfile
	def      string
}

func (y *YAMLConfig) path() (string, error) {
	if y.Path != "" {
		return y.Path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, filepath.FromSlash(y.HomeRel)), nil
}

func (y *YAMLConfig) field(key string) (YAMLField, bool) {
	for _, f := range y.Fields {
		if f.Key == key {
			return f, true
		}
	}
	return YAMLField{}, false
}

// Schema implements ConfigAdapter.
func (y *YAMLConfig) Schema() ConfigSchema {
	fields := make([]ConfigField, 0, len(y.Fields))
	for _, f := range y.Fields {
		fields = append(fields, f.ConfigField)
	}
	return ConfigSchema{Profiles: !y.noProfiles(), Fields: fields, Auth: y.Auth}
}

// loginCovers reports whether a profile may leave the required field key empty:
// key belongs to an account (some method names it) and a ready login method
// does not ask the person for it. A field no method names stays required.
func (y *YAMLConfig) loginCovers(key string) bool {
	account, covered := false, false
	for _, a := range y.Auth {
		asked := containsString(a.Fields, key)
		account = account || asked || containsString(a.Fills, key)
		covered = covered || (a.Method == AuthLogin && a.Ready && !asked)
	}
	return account && covered
}

// noProfiles reports whether the configuration has no profiles (LayoutFlat,
// LayoutRoot): it is reported as the single profile "default".
func (y *YAMLConfig) noProfiles() bool {
	return y.Layout == LayoutFlat || y.Layout == LayoutRoot
}

// section returns the mapping that holds the fields of the profile "default":
// the document root for LayoutRoot, the `default:` section otherwise (nil when
// absent).
func (y *YAMLConfig) section(root *yaml.Node) *yaml.Node {
	if y.Layout == LayoutRoot {
		return root
	}
	return YAMLMapGet(root, "default")
}

// ensureSection is section, creating the `default:` section when absent.
func (y *YAMLConfig) ensureSection(root *yaml.Node) *yaml.Node {
	if y.Layout == LayoutRoot {
		return root
	}
	return YAMLMapEnsure(root, "default")
}

func (y *YAMLConfig) load(path string) (*yaml.Node, *yaml.Node, error) {
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, nil, fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}
	doc := &yaml.Node{}
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := yaml.Unmarshal(raw, doc); err != nil {
			return nil, nil, &ConfigError{Code: "parse", Message: fmt.Sprintf("설정 파일을 해석할 수 없습니다 (%s): %v", path, err)}
		}
	}
	if doc.Kind == 0 {
		doc.Kind = yaml.DocumentNode
		doc.Content = []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, nil, &ConfigError{Code: "parse", Message: "설정 파일의 최상위가 맵이 아닙니다"}
	}
	return doc, doc.Content[0], nil
}

// defaultInSection reports whether the profile "default" is stored in the
// default section of the file at hand.
func (y *YAMLConfig) defaultInSection(root *yaml.Node) bool {
	switch y.Layout {
	case LayoutFlat, LayoutRoot, LayoutDefaultSection:
		return true
	case LayoutDefaultFallback:
		return YAMLMapGet(YAMLMapGet(root, "profiles"), yamlDefaultProfile) == nil
	}
	return false
}

func (y *YAMLConfig) readProfile(root, n *yaml.Node, inSection bool) yamlProfile {
	p := yamlProfile{}
	for _, f := range y.Fields {
		if v := yamlFieldValue(yamlSectionGet(f.place(root, n, inSection)), f); v != "" {
			p[f.Key] = v
		}
	}
	return p
}

func yamlFieldValue(m *yaml.Node, f YAMLField) string {
	v := YAMLMapGet(m, f.yamlKey())
	if v == nil {
		return ""
	}
	switch v.Kind {
	case yaml.ScalarNode:
		return strings.TrimSpace(v.Value)
	case yaml.SequenceNode:
		var items []string
		for _, c := range v.Content {
			if s := strings.TrimSpace(c.Value); s != "" {
				items = append(items, s)
			}
		}
		return strings.Join(items, ",")
	}
	return ""
}

func (y *YAMLConfig) snapshot(root *yaml.Node) *yamlSnap {
	s := &yamlSnap{profiles: map[string]yamlProfile{}}
	section := y.section(root)
	inSection := y.defaultInSection(root)

	if !y.noProfiles() {
		if p := YAMLMapGet(root, "profiles"); p != nil && p.Kind == yaml.MappingNode {
			for i := 0; i+1 < len(p.Content); i += 2 {
				name, n := p.Content[i].Value, p.Content[i+1]
				if n.Kind != yaml.MappingNode {
					continue
				}
				if name == yamlDefaultProfile && inSection {
					continue
				}
				s.order = append(s.order, name)
				s.profiles[name] = y.readProfile(root, n, false)
				if y.Fill != nil {
					y.Fill(root, n, s.profiles[name])
				}
			}
		}
	}
	if inSection {
		dp := y.readProfile(root, section, true)
		if len(dp) > 0 || (y.Declared != nil && section != nil && y.Declared(root, section)) {
			s.order = append([]string{yamlDefaultProfile}, s.order...)
			s.profiles[yamlDefaultProfile] = dp
		}
	}

	s.def = yamlDefaultProfile
	if y.DefaultKey != "" {
		if v := YAMLScalarOf(section, y.DefaultKey); v != "" {
			s.def = v
		}
	}
	return s
}

// aliased reports whether the profile "default" stands for the default key's
// name (AliasDefault).
func (y *YAMLConfig) aliased(s *yamlSnap) bool {
	return y.AliasDefault && s.def != yamlDefaultProfile && s.profiles[s.def] == nil
}

// Entry returns the document root and the mapping that holds the profile name,
// as the file has them now; entry is nil when the file has none.
func (y *YAMLConfig) Entry(name string) (root, entry *yaml.Node, err error) {
	path, err := y.path()
	if err != nil {
		return nil, nil, err
	}
	if _, root, err = y.load(path); err != nil {
		return nil, nil, err
	}
	if name == yamlDefaultProfile && y.defaultInSection(root) {
		return root, y.section(root), nil
	}
	return root, YAMLMapGet(YAMLMapGet(root, "profiles"), name), nil
}

// Read implements ConfigAdapter.
func (y *YAMLConfig) Read(includeSecrets bool) (ConfigState, error) {
	path, err := y.path()
	if err != nil {
		return ConfigState{}, err
	}
	_, root, err := y.load(path)
	if err != nil {
		return ConfigState{}, err
	}
	s := y.snapshot(root)
	st := ConfigState{Profiles: []ConfigProfile{}}
	for _, name := range s.order {
		p := s.profiles[name]
		cp := ConfigProfile{
			Name:       name,
			Default:    name == s.def || (name == yamlDefaultProfile && y.aliased(s)),
			Values:     map[string]string{},
			SecretsSet: []string{},
		}
		secrets := map[string]string{}
		for _, f := range y.Fields {
			if f.Kind == "secret" {
				if v := p[f.Key]; v != "" {
					cp.SecretsSet = append(cp.SecretsSet, f.Key)
					secrets[f.Key] = v
				}
				continue
			}
			cp.Values[f.Key] = p[f.Key]
		}
		if includeSecrets {
			cp.Secrets = secrets
		}
		st.Profiles = append(st.Profiles, cp)
	}
	return st, nil
}

func normalizeList(v string) string {
	var items []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			items = append(items, p)
		}
	}
	return strings.Join(items, ",")
}

// desired merges the incoming state over the current snapshot.
func (y *YAMLConfig) desired(cur *yamlSnap, st ConfigState) (*yamlSnap, error) {
	in := st.Profiles
	if y.noProfiles() {
		if len(in) > 1 {
			return nil, &ConfigError{Code: "invalid", Message: "이 설정은 프로필이 없습니다 — 프로필을 하나만 보낼 수 있습니다"}
		}
		if len(in) == 1 {
			in = []ConfigProfile{in[0]}
			in[0].Name = yamlDefaultProfile
		}
	}

	d := &yamlSnap{profiles: map[string]yamlProfile{}}
	defName := ""
	for _, ip := range in {
		p := yamlProfile{}
		for k, v := range cur.profiles[ip.Name] {
			p[k] = v
		}
		set := func(key, v string, wantSecret bool) error {
			f, ok := y.field(key)
			if !ok || (f.Kind == "secret") != wantSecret {
				where := "values"
				if wantSecret {
					where = "secrets"
				}
				return &ConfigError{Code: "invalid", Message: fmt.Sprintf("프로필 %q: %s에 둘 수 없는 키입니다: %s", ip.Name, where, key)}
			}
			v = strings.TrimSpace(v)
			if f.List {
				v = normalizeList(v)
			}
			if v == "" {
				delete(p, key)
			} else {
				p[key] = v
			}
			return nil
		}
		for k, v := range ip.Values {
			if err := set(k, v, false); err != nil {
				return nil, err
			}
		}
		for k, v := range ip.Secrets {
			if err := set(k, v, true); err != nil {
				return nil, err
			}
		}
		for _, f := range y.Fields {
			if f.Kind == "choice" && p[f.Key] != "" && !containsString(f.Choices, p[f.Key]) {
				return nil, &ConfigError{Code: "invalid", Message: fmt.Sprintf("프로필 %q: %s는 %s 중 하나여야 합니다", ip.Name, f.Key, strings.Join(f.Choices, "|"))}
			}
			if f.Int && p[f.Key] != "" {
				if _, err := strconv.Atoi(p[f.Key]); err != nil {
					return nil, &ConfigError{Code: "invalid", Message: fmt.Sprintf("프로필 %q: %s는 정수여야 합니다", ip.Name, f.Key)}
				}
			}
			if f.Float && p[f.Key] != "" {
				if _, err := strconv.ParseFloat(p[f.Key], 64); err != nil {
					return nil, &ConfigError{Code: "invalid", Message: fmt.Sprintf("프로필 %q: %s는 숫자여야 합니다", ip.Name, f.Key)}
				}
			}
			if p[f.Key] == "" && f.Required {
				if f.Default != "" {
					p[f.Key] = f.Default
					continue
				}
				if y.loginCovers(f.Key) || (y.Covered != nil && y.Covered(p, f.Key)) {
					continue
				}
				return nil, &ConfigError{Code: "invalid", Message: fmt.Sprintf("프로필 %q에 %s가 필요합니다 (새 프로필이거나 기존 값이 없습니다)", ip.Name, f.Key)}
			}
		}
		d.order = append(d.order, ip.Name)
		d.profiles[ip.Name] = p
		if ip.Default {
			defName = ip.Name
		}
	}

	switch {
	case y.DefaultKey == "":
		d.def = yamlDefaultProfile
	case y.aliased(cur) && (defName == "" || defName == yamlDefaultProfile) &&
		d.profiles[yamlDefaultProfile] != nil && d.profiles[cur.def] == nil:
		d.def = cur.def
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

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// diff names what differs between two snapshots; it never includes values.
func (y *YAMLConfig) diff(cur, d *yamlSnap) []string {
	var out []string
	for _, name := range d.order {
		o := cur.profiles[name]
		if o == nil {
			out = append(out, "profiles."+name)
			continue
		}
		for _, f := range y.Fields {
			if o[f.Key] != d.profiles[name][f.Key] {
				out = append(out, "profiles."+name+"."+f.Key)
			}
		}
	}
	for _, name := range cur.order {
		if d.profiles[name] == nil {
			out = append(out, "profiles."+name+" (삭제)")
		}
	}
	if y.DefaultKey != "" && cur.def != d.def && len(d.order) > 0 {
		out = append(out, "default."+y.DefaultKey)
	}
	return out
}

// Apply implements ConfigAdapter.
func (y *YAMLConfig) Apply(st ConfigState) (ConfigApplyResult, error) {
	res := ConfigApplyResult{Changed: []string{}}
	path, err := y.path()
	if err != nil {
		return res, err
	}
	doc, root, err := y.load(path)
	if err != nil {
		return res, err
	}
	cur := y.snapshot(root)
	d, err := y.desired(cur, st)
	if err != nil {
		return res, err
	}
	changed := y.diff(cur, d)
	if len(changed) == 0 {
		return res, nil
	}
	y.write(root, cur, d)

	out, err := encodeYAML(doc)
	if err != nil {
		return res, err
	}

	now := time.Now
	if y.Now != nil {
		now = y.Now
	}
	if res.Backup, err = BackupFile(path, now()); err != nil {
		return res, err
	}
	if err := WriteFileAtomic(path, out); err != nil {
		return res, fmt.Errorf("설정 파일을 쓸 수 없습니다 (%s): %w", path, err)
	}
	res.Changed = changed
	return res, nil
}

// Render implements ConfigRenderer: the YAML Apply would write into an empty
// file for st. It reads and writes no file.
func (y *YAMLConfig) Render(st ConfigState) ([]byte, error) {
	doc := &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}}
	root := doc.Content[0]
	cur := y.snapshot(root)
	d, err := y.desired(cur, st)
	if err != nil {
		return nil, err
	}
	y.write(root, cur, d)
	return encodeYAML(doc)
}

// encodeYAML serializes a document node the way every config writer does.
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

// write edits the node tree so it matches d. Only fields that differ from cur
// are touched; keys outside Fields and comments stay.
func (y *YAMLConfig) write(root *yaml.Node, cur, d *yamlSnap) {
	inSection := y.defaultInSection(root)

	for _, name := range cur.order {
		if d.profiles[name] != nil {
			continue
		}
		if name == yamlDefaultProfile && inSection {
			section := y.section(root)
			for _, f := range y.Fields {
				YAMLMapDel(yamlSectionGet(f.place(root, section, true)), f.yamlKey())
			}
			if y.Finish != nil && section != nil {
				y.Finish(root, section, false, cur.profiles[name], nil)
			}
			continue
		}
		YAMLMapDel(YAMLMapGet(root, "profiles"), name)
	}

	for _, name := range d.order {
		var base *yaml.Node
		top := name == yamlDefaultProfile && inSection
		if top {
			base = y.ensureSection(root)
		} else {
			base = YAMLMapEnsure(YAMLMapEnsure(root, "profiles"), name)
		}
		old := cur.profiles[name]
		for _, f := range y.Fields {
			nv := d.profiles[name][f.Key]
			if old != nil && old[f.Key] == nv {
				continue
			}
			from, path := f.place(root, base, top)
			if nv == "" {
				YAMLMapDel(yamlSectionGet(from, path), f.yamlKey())
				continue
			}
			target := yamlSectionEnsure(from, path)
			switch {
			case f.List:
				YAMLMapSetList(target, f.yamlKey(), strings.Split(nv, ","))
			case f.Int:
				YAMLMapSet(target, f.yamlKey(), nv)
				YAMLMapGet(target, f.yamlKey()).Tag = "!!int"
			case f.Float:
				YAMLMapSet(target, f.yamlKey(), nv)
				YAMLMapGet(target, f.yamlKey()).Tag = "!!float"
			default:
				YAMLMapSet(target, f.yamlKey(), nv)
			}
		}
	}

	if y.Finish != nil {
		for _, name := range d.order {
			named := !(name == yamlDefaultProfile && inSection)
			entry := y.section(root)
			if named {
				entry = YAMLMapGet(YAMLMapGet(root, "profiles"), name)
			}
			y.Finish(root, entry, named, cur.profiles[name], d.profiles[name])
		}
	}

	if p := YAMLMapGet(root, "profiles"); p != nil && p.Kind == yaml.MappingNode && len(p.Content) == 0 {
		YAMLMapDel(root, "profiles")
	}
	if y.DefaultKey != "" && len(d.order) > 0 && cur.def != d.def {
		YAMLMapSet(y.ensureSection(root), y.DefaultKey, d.def)
	}
}

// Verify implements ConfigAdapter by running the CLI's lightest read command.
func (y *YAMLConfig) Verify(ctx context.Context, profile string) (ConfigVerifyResult, error) {
	if y.Bin == "" {
		return ConfigVerifyResult{}, errors.New("원본 CLI 실행 파일을 알 수 없습니다")
	}
	var args []string
	if y.ExplicitPath {
		path, err := y.path()
		if err != nil {
			return ConfigVerifyResult{}, err
		}
		args = append(args, "--config", path)
	}
	if profile != "" && !y.noProfiles() {
		args = append(args, "--profile", profile)
	}
	base := args[:len(args):len(args)]
	args = append(args, y.VerifyArgs...)
	start := time.Now()
	data, err := Run(ctx, y.Bin, args)
	if err != nil {
		return ConfigVerifyResult{OK: false, Message: err.Error()}, nil
	}
	res := ConfigVerifyResult{OK: true, Message: "연결됨"}
	var m map[string]any
	if json.Unmarshal(data, &m) == nil {
		detail := map[string]any{}
		for _, k := range y.DetailKeys {
			if v, ok := m[k]; ok {
				detail[k] = v
			}
		}
		if len(detail) > 0 {
			res.Detail = detail
		}
	}
	if email := y.email(ctx, start, base); email != "" {
		if res.Detail == nil {
			res.Detail = map[string]any{}
		}
		res.Detail["email"] = email
	}
	return res, nil
}

// email runs the Email hook within its time limits. base is the --config and
// --profile of the check, start the time the check began.
func (y *YAMLConfig) email(ctx context.Context, start time.Time, base []string) string {
	if y.Email == nil {
		return ""
	}
	deadline := time.Now().Add(emailTimeout)
	if last := start.Add(emailDeadline); last.Before(deadline) {
		deadline = last
	}
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	if ctx.Err() != nil {
		return ""
	}
	return y.Email(ctx, func(ctx context.Context, args ...string) (json.RawMessage, error) {
		ctx, cancel := context.WithTimeout(ctx, emailCommand)
		defer cancel()
		return Run(ctx, y.Bin, append(base, args...))
	})
}

// YAMLMapGet returns m[key] of a mapping node, or nil.
func YAMLMapGet(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// YAMLMapEnsure returns m[key] as a mapping, creating (or replacing a null
// value with) an empty one.
func YAMLMapEnsure(m *yaml.Node, key string) *yaml.Node {
	if v := YAMLMapGet(m, key); v != nil {
		if v.Kind == yaml.MappingNode {
			return v
		}
		*v = yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		return v
	}
	v := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
	return v
}

// YAMLMapSet sets m[key] to a string, keeping the comments of an existing
// value.
func YAMLMapSet(m *yaml.Node, key, value string) {
	if v := YAMLMapGet(m, key); v != nil {
		v.Kind, v.Tag, v.Value, v.Style, v.Content = yaml.ScalarNode, "!!str", value, 0, nil
		return
	}
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value})
}

// YAMLMapSetList sets m[key] to a sequence of strings.
func YAMLMapSetList(m *yaml.Node, key string, items []string) {
	seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, it := range items {
		seq.Content = append(seq.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: it})
	}
	if v := YAMLMapGet(m, key); v != nil {
		seq.HeadComment, seq.LineComment, seq.FootComment = v.HeadComment, v.LineComment, v.FootComment
		*v = *seq
		return
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, seq)
}

// YAMLMapDel removes m[key] from a mapping node.
func YAMLMapDel(m *yaml.Node, key string) {
	if m == nil || m.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = append(m.Content[:i], m.Content[i+2:]...)
			return
		}
	}
}

// YAMLScalarOf returns the trimmed scalar m[key], or "".
func YAMLScalarOf(m *yaml.Node, key string) string {
	if v := YAMLMapGet(m, key); v != nil && v.Kind == yaml.ScalarNode {
		return strings.TrimSpace(v.Value)
	}
	return ""
}

// yamlSectionGet returns the mapping named by a dotted path from root (root
// itself for an empty path), or nil when any part is missing.
func yamlSectionGet(root *yaml.Node, path string) *yaml.Node {
	n := root
	for _, part := range yamlPathParts(path) {
		if n = YAMLMapGet(n, part); n == nil {
			return nil
		}
	}
	return n
}

// yamlSectionEnsure is yamlSectionGet that creates the missing mappings.
func yamlSectionEnsure(root *yaml.Node, path string) *yaml.Node {
	n := root
	for _, part := range yamlPathParts(path) {
		n = YAMLMapEnsure(n, part)
	}
	return n
}

func yamlPathParts(path string) []string {
	if path == "" {
		return nil
	}
	return strings.Split(path, ".")
}
