// @author Seok Kyun. Choi.
// @since 2026-11-06
// Package config implements the Hive `config` command contract for diskman-mcp
// on top of diskman's own files in its config directory: rules.yaml (user
// cleanup rules, exposed as the list "rules") and config.yaml (stale and
// exclude settings, exposed as fields of the single profile "default").
//
// Of the agent section of config.yaml only delete_requires_tty is in the
// schema; agent.detect_env is the last guard against agent deletion, so it is
// outside the schema and apply leaves it untouched. Before writing, apply asks diskman itself to
// load the planned files (`diskman --agent clean --rules`) and refuses to write
// when diskman reports warnings, because diskman silently discards a rules file
// that has any error.
package config

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

const (
	rulesFile  = "rules.yaml"
	configFile = "config.yaml"
	listRules  = "rules"
	profile    = "default"
)

// kinds of stored value.
const (
	kScalar = iota
	kBool
	kArray
)

// fieldSpec maps one schema key to its place in a YAML file.
type fieldSpec struct {
	climcp.ConfigField
	path []string // config.yaml: key path; rules.yaml: single key
	kind int
}

var settingFields = []fieldSpec{
	{ConfigField: climcp.ConfigField{Key: "stale_enabled", Label: "오래되고 큰 항목 찾기", Kind: "choice", Choices: []string{"true", "false"}, Help: "false면 stale 그룹을 찾지 않는다. 비우면 diskman 기본값"}, path: []string{"stale", "enabled"}, kind: kBool},
	{ConfigField: climcp.ConfigField{Key: "stale_paths", Label: "stale 대상 경로", Kind: "text", Multi: true, Help: `JSON 문자열 배열(glob 없음). 예: ["~/Downloads","/Volumes/Develop/archive"]. 여기 적은 경로 아래만 stale 삭제가 허용된다`}, path: []string{"stale", "paths"}, kind: kArray},
	{ConfigField: climcp.ConfigField{Key: "stale_older_than", Label: "stale 기준 기간", Kind: "text", Help: "예: 180d"}, path: []string{"stale", "older_than"}, kind: kScalar},
	{ConfigField: climcp.ConfigField{Key: "stale_min_size", Label: "stale 최소 크기", Kind: "text", Help: "예: 500MB (KB·MB·GB·TB)"}, path: []string{"stale", "min_size"}, kind: kScalar},
	{ConfigField: climcp.ConfigField{Key: "stale_exclude", Label: "stale 제외", Kind: "text", Multi: true, Help: `JSON 문자열 배열. 이름 또는 경로 glob(* ?). "/"가 있으면 전체 경로, 없으면 이름에 맞춘다`}, path: []string{"stale", "exclude"}, kind: kArray},
	{ConfigField: climcp.ConfigField{Key: "agent_delete_requires_tty", Label: "삭제에 사람 터미널 요구", Kind: "choice", Choices: []string{"true", "false"}, Default: "true", Help: "false면 하이브 데몬이 승인한 규칙을 자동으로 지우도록 허용한다(뜻이 반대: true = 막음). agent.detect_env는 스키마 밖이라 건드리지 않는다"}, path: []string{"agent", "delete_requires_tty"}, kind: kBool},
	{ConfigField: climcp.ConfigField{Key: "clean_exclude", Label: "정리 제외", Kind: "text", Multi: true, Help: `JSON 문자열 배열. 규칙이 찾은 경로 중 제외할 이름 또는 경로 glob`}, path: []string{"clean", "exclude"}, kind: kArray},
}

var ruleFields = []fieldSpec{
	{ConfigField: climcp.ConfigField{Key: "name", Label: "이름", Kind: "text"}, path: []string{"name"}},
	{ConfigField: climcp.ConfigField{Key: "group", Label: "그룹", Kind: "choice", Required: true, Choices: []string{"safe", "review"}}, path: []string{"group"}},
	{ConfigField: climcp.ConfigField{Key: "paths", Label: "대상 경로", Kind: "text", Multi: true, Help: `JSON 문자열 배열. ~ 확장, glob(* ?). 예: ["~/Library/Caches/go-build"]`}, path: []string{"paths"}, kind: kArray},
	{ConfigField: climcp.ConfigField{Key: "action", Label: "동작", Kind: "choice", Required: true, Choices: []string{"contents", "remove", "command", "files"}}, path: []string{"action"}},
	{ConfigField: climcp.ConfigField{Key: "reason", Label: "지워도 되는 이유", Kind: "text", Required: true}, path: []string{"reason"}},
	{ConfigField: climcp.ConfigField{Key: "regen", Label: "지운 뒤", Kind: "text"}, path: []string{"regen"}},
	{ConfigField: climcp.ConfigField{Key: "command", Label: "실행 명령", Kind: "text", Multi: true, Help: `action이 command일 때. JSON 문자열 배열. 예: ["go","clean","-cache"]`}, path: []string{"command"}, kind: kArray},
	{ConfigField: climcp.ConfigField{Key: "requires", Label: "필요한 실행 파일", Kind: "text", Help: "PATH에 없으면 규칙이 꺼진다"}, path: []string{"requires"}},
	{ConfigField: climcp.ConfigField{Key: "app", Label: "앱 이름", Kind: "text", Help: "표시용"}, path: []string{"app"}},
	{ConfigField: climcp.ConfigField{Key: "name_glob", Label: "파일 이름 패턴", Kind: "text", Multi: true, Help: `action이 files일 때 필수. JSON 문자열 배열. 예: ["*.log"]`}, path: []string{"name_glob"}, kind: kArray},
	{ConfigField: climcp.ConfigField{Key: "older_than", Label: "기준 기간", Kind: "text", Help: "예: 7d"}, path: []string{"older_than"}},
	{ConfigField: climcp.ConfigField{Key: "marker", Label: "앱 루트 표지", Kind: "text", Multi: true, Help: `JSON 문자열 배열. 앱 루트 바로 아래에 하나라도 있어야 매칭`}, path: []string{"marker"}, kind: kArray},
	{ConfigField: climcp.ConfigField{Key: "estimate", Label: "크기 의미", Kind: "choice", Choices: []string{"exact", "max"}, Help: "action이 command일 때"}, path: []string{"estimate"}},
	{ConfigField: climcp.ConfigField{Key: "os", Label: "운영체제", Kind: "text", Help: "생략하면 darwin"}, path: []string{"os"}},
	{ConfigField: climcp.ConfigField{Key: "disabled", Label: "끄기", Kind: "choice", Choices: []string{"true", "false"}, Help: "내장 규칙을 끄려면 같은 id로 true"}, path: []string{"disabled"}, kind: kBool},
}

var (
	reDuration = regexp.MustCompile(`^[0-9]+d$`)
	reSize     = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?(KB|MB|GB|TB)$`)
)

// Adapter reads and writes diskman's config directory.
type Adapter struct {
	Bin string
	Dir string
	Now func() time.Time
}

// New returns the `config` adapter. bin is the diskman executable used to
// validate and verify; dir is diskman's config directory (empty means
// $XDG_CONFIG_HOME/diskman, else ~/.config/diskman).
func New(bin, dir string) *Adapter { return &Adapter{Bin: bin, Dir: dir, Now: time.Now} }

func (a *Adapter) dir() (string, error) {
	if a.Dir != "" {
		return a.Dir, nil
	}
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "diskman"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("홈 디렉터리를 찾을 수 없습니다: %w", err)
	}
	return filepath.Join(home, ".config", "diskman"), nil
}

func fieldsOf(specs []fieldSpec) []climcp.ConfigField {
	out := make([]climcp.ConfigField, len(specs))
	for i, s := range specs {
		out[i] = s.ConfigField
	}
	return out
}

// Schema implements climcp.ConfigAdapter.
func (a *Adapter) Schema() climcp.ConfigSchema {
	return climcp.ConfigSchema{
		Profiles: false,
		Fields:   fieldsOf(settingFields),
		Lists:    []climcp.ConfigList{{Key: listRules, Label: "정리 규칙", Fields: fieldsOf(ruleFields), AIWritable: false}},
	}
}

// file is one YAML file: its path, raw bytes (nil when absent) and node tree.
type file struct {
	path string
	raw  []byte
	root *yaml.Node // document node
}

// load reads a YAML file. seq selects whether the empty document is a
// sequence (rules.yaml) or a mapping (config.yaml).
func load(path string, seq bool) (*file, error) {
	f := &file{path: path}
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		f.root = emptyDoc(seq)
		return f, nil
	}
	if err != nil {
		return nil, fmt.Errorf("설정 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}
	f.raw = raw
	if strings.TrimSpace(string(raw)) == "" {
		f.root = emptyDoc(seq)
		return f, nil
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, &climcp.ConfigError{Code: "invalid", Message: filepath.Base(path) + "을 해석할 수 없습니다: " + err.Error()}
	}
	want := yaml.MappingNode
	if seq {
		want = yaml.SequenceNode
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != want {
		if !(doc.Kind == yaml.DocumentNode && len(doc.Content) == 1 && doc.Content[0].Tag == "!!null") {
			return nil, &climcp.ConfigError{Code: "invalid", Message: filepath.Base(path) + "의 최상위 모양이 올바르지 않습니다"}
		}
		f.root = emptyDoc(seq)
		return f, nil
	}
	f.root = &doc
	return f, nil
}

func emptyDoc(seq bool) *yaml.Node {
	k := yaml.MappingNode
	if seq {
		k = yaml.SequenceNode
	}
	return &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: k}}}
}

func (f *file) body() *yaml.Node { return f.root.Content[0] }

func (f *file) encode() ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(f.root); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func mapGet(m *yaml.Node, key string) *yaml.Node {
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

func mapDel(m *yaml.Node, key string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = append(m.Content[:i], m.Content[i+2:]...)
			return
		}
	}
}

func mapSet(m *yaml.Node, key string, v *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			// keep the comments of the old value
			v.HeadComment, v.LineComment, v.FootComment = m.Content[i+1].HeadComment, m.Content[i+1].LineComment, m.Content[i+1].FootComment
			m.Content[i+1] = v
			return
		}
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
}

// getAt follows a key path; nil when any step is missing.
func getAt(m *yaml.Node, path []string) *yaml.Node {
	n := m
	for _, k := range path {
		if n = mapGet(n, k); n == nil {
			return nil
		}
	}
	return n
}

// render turns a stored node into the contract string ("" when absent).
func render(n *yaml.Node, kind int) string {
	if n == nil {
		return ""
	}
	if kind == kArray {
		if n.Kind != yaml.SequenceNode {
			return n.Value
		}
		items := []string{}
		for _, c := range n.Content {
			items = append(items, c.Value)
		}
		b, _ := json.Marshal(items)
		return string(b)
	}
	return n.Value
}

// canonValue normalises a requested value so equal values compare equal.
func canonValue(s fieldSpec, v string) (string, error) {
	if s.kind == kArray {
		var arr []string
		if err := json.Unmarshal([]byte(v), &arr); err != nil || arr == nil {
			return "", fmt.Errorf("%s는 JSON 문자열 배열이어야 합니다", s.Key)
		}
		b, _ := json.Marshal(arr)
		return string(b), nil
	}
	if s.Kind == "choice" {
		ok := false
		for _, c := range s.Choices {
			ok = ok || c == v
		}
		if !ok {
			return "", fmt.Errorf("%s는 %s 중 하나여야 합니다", s.Key, strings.Join(s.Choices, "·"))
		}
	}
	return v, nil
}

func valueNode(s fieldSpec, v string) *yaml.Node {
	switch s.kind {
	case kArray:
		var arr []string
		_ = json.Unmarshal([]byte(v), &arr)
		n := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, it := range arr {
			n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: it})
		}
		return n
	case kBool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: v}
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v}
}

// setAt sets (or, for "", removes) the value at a key path, creating parent
// mappings and dropping parents it leaves empty.
func setAt(m *yaml.Node, s fieldSpec, v string) {
	parents := []*yaml.Node{m}
	for _, k := range s.path[:len(s.path)-1] {
		next := mapGet(parents[len(parents)-1], k)
		if next == nil || next.Kind != yaml.MappingNode {
			if v == "" {
				return
			}
			next = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
			mapSet(parents[len(parents)-1], k, next)
		}
		parents = append(parents, next)
	}
	last := s.path[len(s.path)-1]
	leaf := parents[len(parents)-1]
	if v == "" {
		mapDel(leaf, last)
		for i := len(parents) - 1; i > 0 && len(parents[i].Content) == 0; i-- {
			mapDel(parents[i-1], s.path[i-1])
		}
		return
	}
	mapSet(leaf, last, valueNode(s, v))
}

func invalid(format string, args ...any) error {
	return &climcp.ConfigError{Code: "invalid", Message: fmt.Sprintf(format, args...)}
}

// Read implements climcp.ConfigAdapter. Only the user's files are read;
// built-in rules are not part of the configuration. There are no secrets.
func (a *Adapter) Read(bool) (climcp.ConfigState, error) {
	dir, err := a.dir()
	if err != nil {
		return climcp.ConfigState{}, err
	}
	cfg, err := load(filepath.Join(dir, configFile), false)
	if err != nil {
		return climcp.ConfigState{}, err
	}
	rules, err := load(filepath.Join(dir, rulesFile), true)
	if err != nil {
		return climcp.ConfigState{}, err
	}
	vals := map[string]string{}
	for _, s := range settingFields {
		if v := render(getAt(cfg.body(), s.path), s.kind); v != "" {
			vals[s.Key] = v
		}
	}
	st := climcp.ConfigState{Profiles: []climcp.ConfigProfile{}, Lists: map[string][]climcp.ConfigRow{}}
	if len(vals) > 0 {
		st.Profiles = append(st.Profiles, climcp.ConfigProfile{Name: profile, Default: true, Values: vals, SecretsSet: []string{}})
	}
	rows := []climcp.ConfigRow{}
	for _, n := range rules.body().Content {
		id := render(mapGet(n, "id"), kScalar)
		if id == "" {
			continue
		}
		rv := map[string]string{}
		for _, s := range ruleFields {
			if v := render(mapGet(n, s.path[0]), s.kind); v != "" {
				rv[s.Key] = v
			}
		}
		rows = append(rows, climcp.ConfigRow{ID: id, Values: rv})
	}
	st.Lists[listRules] = rows
	return st, nil
}

func settingSpec(key string) (fieldSpec, bool) {
	for _, s := range settingFields {
		if s.Key == key {
			return s, true
		}
	}
	return fieldSpec{}, false
}

func checkSetting(s fieldSpec, v string) error {
	switch s.Key {
	case "stale_older_than":
		if !reDuration.MatchString(v) {
			return invalid("stale_older_than은 <일수>d 형식이어야 합니다 (예: 180d)")
		}
	case "stale_min_size":
		if !reSize.MatchString(v) {
			return invalid("stale_min_size는 KB·MB·GB·TB 단위의 크기여야 합니다 (예: 500MB)")
		}
	}
	return nil
}

// applySettings edits the config.yaml tree for the requested profile values
// and returns the changed keys.
func applySettings(cfg *file, in climcp.ConfigProfile) ([]string, error) {
	if len(in.Secrets) > 0 || len(in.SecretsSet) > 0 {
		return nil, invalid("비밀 칸이 없습니다")
	}
	for k := range in.Values {
		if _, ok := settingSpec(k); !ok {
			return nil, invalid("스키마에 없는 칸입니다: %s", k)
		}
	}
	var changed []string
	for _, s := range settingFields {
		v, given := in.Values[s.Key]
		if !given {
			continue
		}
		if v != "" {
			var err error
			if v, err = canonValue(s, v); err != nil {
				return nil, invalid("%s", err.Error())
			}
			if err := checkSetting(s, v); err != nil {
				return nil, err
			}
		}
		if render(getAt(cfg.body(), s.path), s.kind) == v {
			continue
		}
		setAt(cfg.body(), s, v)
		changed = append(changed, profile+"."+s.Key)
	}
	return changed, nil
}

// applyRules makes rules.yaml hold exactly the requested rows. Unchanged rows
// keep their nodes (and comments); a value key that is absent keeps the stored
// value of the row with the same id, "" removes it.
func applyRules(f *file, want []climcp.ConfigRow) ([]string, error) {
	old := map[string]*yaml.Node{}
	var oldOrder []string
	for _, n := range f.body().Content {
		id := render(mapGet(n, "id"), kScalar)
		if id != "" {
			old[id] = n
			oldOrder = append(oldOrder, id)
		}
	}
	allowed := map[string]fieldSpec{}
	for _, s := range ruleFields {
		allowed[s.Key] = s
	}
	var changed []string
	seen := map[string]bool{}
	var next []*yaml.Node
	for _, w := range want {
		if len(w.Secrets) > 0 || len(w.SecretsSet) > 0 {
			return nil, invalid("rules %q: 비밀 칸이 없습니다", w.ID)
		}
		if strings.TrimSpace(w.ID) == "" {
			return nil, invalid("rules: id가 빈 행이 있습니다")
		}
		if seen[w.ID] {
			return nil, invalid("rules: id가 겹칩니다: %s", w.ID)
		}
		seen[w.ID] = true
		for k := range w.Values {
			if _, ok := allowed[k]; !ok {
				return nil, invalid("rules %q: 스키마에 없는 칸입니다: %s", w.ID, k)
			}
		}
		n, existed := old[w.ID]
		if !existed {
			n = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
			mapSet(n, "id", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: w.ID})
			changed = append(changed, listRules+"."+w.ID)
		}
		rowChanged := !existed
		for _, s := range ruleFields {
			v, given := w.Values[s.Key]
			if !given {
				continue
			}
			if v != "" {
				var err error
				if v, err = canonValue(s, v); err != nil {
					return nil, invalid("rules %q: %s", w.ID, err.Error())
				}
			}
			if render(mapGet(n, s.path[0]), s.kind) == v {
				continue
			}
			setAt(n, s, v)
			rowChanged = true
		}
		if existed && rowChanged {
			changed = append(changed, listRules+"."+w.ID)
		}
		next = append(next, n)
	}
	for _, id := range oldOrder {
		if !seen[id] {
			changed = append(changed, listRules+"."+id)
		}
	}
	// Rows without an id are dropped only when something else changes.
	if len(changed) > 0 {
		f.body().Content = next
		f.body().Style = 0
	}
	return changed, nil
}

type diskmanEnvelope struct {
	OK       bool                            `json:"ok"`
	Data     json.RawMessage                 `json:"data"`
	Error    *struct{ Code, Message string } `json:"error"`
	Warnings []string                        `json:"warnings"`
}

// listRulesWith runs `diskman --agent clean --rules` with XDG_CONFIG_HOME
// pointing at a temp directory that holds copies of the given files.
func (a *Adapter) listRulesWith(ctx context.Context, files map[string][]byte) (diskmanEnvelope, error) {
	var env diskmanEnvelope
	if a.Bin == "" {
		return env, fmt.Errorf("diskman 실행 파일을 찾을 수 없습니다")
	}
	tmp, err := os.MkdirTemp("", "diskman-config-*")
	if err != nil {
		return env, err
	}
	defer os.RemoveAll(tmp)
	if err := os.MkdirAll(filepath.Join(tmp, "diskman"), 0o700); err != nil {
		return env, err
	}
	for name, b := range files {
		if err := os.WriteFile(filepath.Join(tmp, "diskman", name), b, 0o600); err != nil {
			return env, err
		}
	}
	cmd := exec.CommandContext(ctx, a.Bin, "--agent", "clean", "--rules")
	cmd.Env = append(os.Environ(), "XDG_CONFIG_HOME="+tmp)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	runErr := cmd.Run()
	if err := json.Unmarshal(stdout.Bytes(), &env); err != nil {
		if runErr != nil {
			return env, fmt.Errorf("diskman 실행 실패: %v (%s)", runErr, strings.TrimSpace(stderr.String()))
		}
		return env, fmt.Errorf("diskman 응답을 해석할 수 없습니다: %w", err)
	}
	if !env.OK {
		msg := "ok=false"
		if env.Error != nil {
			msg = env.Error.Code + ": " + env.Error.Message
		}
		return env, fmt.Errorf("diskman 실패: %s", msg)
	}
	return env, nil
}

// Apply implements climcp.ConfigAdapter. The "default" profile values are
// merged into config.yaml (absent profile = settings untouched); the rows of
// the "rules" list replace rules.yaml's rules (absent list = untouched).
func (a *Adapter) Apply(state climcp.ConfigState) (climcp.ConfigApplyResult, error) {
	for k := range state.Lists {
		if k != listRules {
			return climcp.ConfigApplyResult{}, invalid("알 수 없는 목록: %s", k)
		}
	}
	if len(state.Profiles) > 1 || (len(state.Profiles) == 1 && state.Profiles[0].Name != profile) {
		return climcp.ConfigApplyResult{}, invalid("diskman은 프로필이 없습니다 — default 하나만 보낼 수 있습니다")
	}
	dir, err := a.dir()
	if err != nil {
		return climcp.ConfigApplyResult{}, err
	}
	cfg, err := load(filepath.Join(dir, configFile), false)
	if err != nil {
		return climcp.ConfigApplyResult{}, err
	}
	rules, err := load(filepath.Join(dir, rulesFile), true)
	if err != nil {
		return climcp.ConfigApplyResult{}, err
	}
	var changed []string
	cfgChanged, rulesChanged := false, false
	if len(state.Profiles) == 1 {
		c, err := applySettings(cfg, state.Profiles[0])
		if err != nil {
			return climcp.ConfigApplyResult{}, err
		}
		changed, cfgChanged = append(changed, c...), len(c) > 0
	}
	if want, ok := state.Lists[listRules]; ok {
		c, err := applyRules(rules, want)
		if err != nil {
			return climcp.ConfigApplyResult{}, err
		}
		changed, rulesChanged = append(changed, c...), len(c) > 0
	}
	if len(changed) == 0 {
		return climcp.ConfigApplyResult{Changed: []string{}}, nil
	}

	out := map[string][]byte{}
	for _, c := range []struct {
		f       *file
		changed bool
	}{{cfg, cfgChanged}, {rules, rulesChanged}} {
		if !c.changed {
			if c.f.raw != nil {
				out[filepath.Base(c.f.path)] = c.f.raw
			}
			continue
		}
		b, err := c.f.encode()
		if err != nil {
			return climcp.ConfigApplyResult{}, err
		}
		out[filepath.Base(c.f.path)] = b
	}
	// Ask diskman before writing: it drops a rules file with any error.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	env, err := a.listRulesWith(ctx, out)
	if err != nil {
		return climcp.ConfigApplyResult{}, &climcp.ConfigError{Code: "error", Message: "diskman으로 검사할 수 없어 쓰지 않았습니다: " + err.Error()}
	}
	if len(env.Warnings) > 0 {
		return climcp.ConfigApplyResult{}, invalid("diskman이 경고를 냈습니다 — 파일을 쓰지 않았습니다: %s", strings.Join(env.Warnings, "; "))
	}

	backup := ""
	if cfgChanged && cfg.raw != nil || rulesChanged && rules.raw != nil {
		backup = filepath.Join(dir, "backup-"+a.Now().Format("20060102150405"))
		if err := os.MkdirAll(backup, 0o700); err != nil {
			return climcp.ConfigApplyResult{}, fmt.Errorf("백업 디렉터리를 만들 수 없습니다 (%s): %w", backup, err)
		}
		for _, c := range []struct {
			f       *file
			changed bool
		}{{cfg, cfgChanged}, {rules, rulesChanged}} {
			if c.changed && c.f.raw != nil {
				if err := os.WriteFile(filepath.Join(backup, filepath.Base(c.f.path)), c.f.raw, 0o600); err != nil {
					return climcp.ConfigApplyResult{}, fmt.Errorf("백업을 쓸 수 없습니다: %w", err)
				}
			}
		}
	}
	for _, c := range []struct {
		f       *file
		changed bool
	}{{cfg, cfgChanged}, {rules, rulesChanged}} {
		if !c.changed {
			continue
		}
		if err := climcp.WriteFileAtomic(c.f.path, out[filepath.Base(c.f.path)]); err != nil {
			return climcp.ConfigApplyResult{}, fmt.Errorf("설정 파일을 쓸 수 없습니다 (%s): %w", c.f.path, err)
		}
	}
	sort.Strings(changed)
	return climcp.ConfigApplyResult{Changed: changed, Backup: backup}, nil
}

// Verify implements climcp.ConfigAdapter: diskman must load the real files
// without warnings. The profile argument is ignored.
func (a *Adapter) Verify(ctx context.Context, _ string) (climcp.ConfigVerifyResult, error) {
	dir, err := a.dir()
	if err != nil {
		return climcp.ConfigVerifyResult{}, err
	}
	files := map[string][]byte{}
	for _, name := range []string{configFile, rulesFile} {
		if b, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
			files[name] = b
		}
	}
	env, err := a.listRulesWith(ctx, files)
	if err != nil {
		return climcp.ConfigVerifyResult{OK: false, Message: err.Error()}, nil
	}
	if len(env.Warnings) > 0 {
		return climcp.ConfigVerifyResult{OK: false, Message: "diskman이 설정에 경고를 냈습니다: " + strings.Join(env.Warnings, "; "), Detail: map[string]any{"warnings": env.Warnings}}, nil
	}
	var rs []struct {
		Source string `json:"source"`
	}
	counts := map[string]any{}
	if json.Unmarshal(env.Data, &rs) == nil {
		for _, r := range rs {
			n, _ := counts[r.Source].(int)
			counts[r.Source] = n + 1
		}
	}
	return climcp.ConfigVerifyResult{OK: true, Message: "diskman clean --rules 성공 (경고 없음)", Detail: counts}, nil
}
