// @author Seok Kyun. Choi.
// @since 2026-11-05
package climcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ConfigStandard is the version of the `config` command contract this package
// implements. `config schema` reports it as "standard".
const ConfigStandard = 1

// maxConfigInput bounds the JSON a `config apply` reads from standard input.
const maxConfigInput = 4 << 20

// ConfigField describes one input of a configuration. Kind is one of "text",
// "secret", "choice" or "file".
type ConfigField struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Kind     string   `json:"kind"`
	Required bool     `json:"required"`
	Default  string   `json:"default,omitempty"`
	Choices  []string `json:"choices,omitempty"`
	Help     string   `json:"help,omitempty"`
	// Multi marks a text field whose value is several lines stored as a JSON
	// array of strings; a settings screen edits it one line at a time.
	Multi bool `json:"multi,omitempty"`
}

// ConfigList describes a multi-row item of a configuration (for example a
// list of tunnels). AIWritable is false unless the rows are safe for an agent
// to change.
type ConfigList struct {
	Key        string        `json:"key"`
	Label      string        `json:"label"`
	Fields     []ConfigField `json:"fields"`
	AIWritable bool          `json:"ai_writable"`
}

// The values of ConfigAuth.Method.
const (
	AuthLogin = "login"
	AuthKey   = "key"
)

// ConfigAuth is one way of connecting an account. Fields are the schema fields
// a person fills in; Fills are the secret fields the method obtains by itself.
// ID tells apart two ways of the same Method. Ready is false while the method
// cannot be used (for example the CLI has no login yet).
type ConfigAuth struct {
	Method string   `json:"method"`
	ID     string   `json:"id,omitempty"`
	Label  string   `json:"label,omitempty"`
	Fields []string `json:"fields"`
	Fills  []string `json:"fills,omitempty"`
	Ready  bool     `json:"ready"`
	// ReadyServices names the services a login can be asked for right now, and
	// NotReadyReason says why there is none: "preparing" (not opened yet) or
	// "unreachable" (the login service cannot be reached).
	ReadyServices  []string `json:"ready_services,omitempty"`
	NotReadyReason string   `json:"not_ready_reason,omitempty"`
	// WebReturn says the login can be finished in a browser of another device
	// (the CLI knows `auth login --return-to`). It tells what the CLI is able
	// to do, not whether the login is open: Ready says that.
	WebReturn bool `json:"web_return,omitempty"`
}

// KeyAuth is the ready method that connects with the values of fields.
func KeyAuth(fields ...string) ConfigAuth {
	return ConfigAuth{Method: AuthKey, Fields: fields, Ready: true}
}

// ConfigSchema is the output of `config schema`.
type ConfigSchema struct {
	Standard int           `json:"standard"`
	Profiles bool          `json:"profiles"`
	Fields   []ConfigField `json:"fields"`
	Lists    []ConfigList  `json:"lists"`
	// EnvConfig is true when the program takes its configuration from the
	// HIVE_CLI_CONFIG environment variable (see ApplyRuntimeConfig).
	EnvConfig bool `json:"env_config,omitempty"`
	// Auth lists the ways of connecting an account; empty when there is no
	// account.
	Auth []ConfigAuth `json:"auth"`
}

// ConfigProfile is one profile of a configuration. Values holds the non-secret
// fields. SecretsSet names the secret fields that have a value. Secrets holds
// the secret values themselves; it is filled by `config export` and read by
// `config apply`, and is never part of `config get`.
type ConfigProfile struct {
	Name       string            `json:"name"`
	Default    bool              `json:"default"`
	Values     map[string]string `json:"values"`
	SecretsSet []string          `json:"secrets_set"`
	Secrets    map[string]string `json:"secrets,omitempty"`
}

// ConfigRow is one row of a ConfigList, shaped like a ConfigProfile without a
// default flag.
type ConfigRow struct {
	ID         string            `json:"id"`
	Values     map[string]string `json:"values"`
	SecretsSet []string          `json:"secrets_set,omitempty"`
	Secrets    map[string]string `json:"secrets,omitempty"`
}

// ConfigState is the whole configuration: what `get` and `export` print and
// what `apply` reads.
type ConfigState struct {
	Profiles []ConfigProfile        `json:"profiles"`
	Lists    map[string][]ConfigRow `json:"lists,omitempty"`
}

// ConfigApplyResult is the output of `config apply`. Changed names the
// profiles and keys that changed (never their values). Backup is the path of
// the copy of the previous file, or "" when nothing was written or the file
// did not exist.
type ConfigApplyResult struct {
	Changed []string `json:"changed"`
	Backup  string   `json:"backup"`
}

// ConfigVerifyResult is the output of `config verify`. A failed connection is
// ok=false with exit code 0: the command itself worked.
//
// SecretsChanged is the Hive standard signal that the CLI rewrote a secret
// itself (for example a rotated refresh token), so Hive should call
// `config export` and store the new value. It is the first field so it prints
// at the top of the JSON, and it is omitted when false.
type ConfigVerifyResult struct {
	SecretsChanged bool           `json:"secrets_changed,omitempty"`
	OK             bool           `json:"ok"`
	Message        string         `json:"message"`
	Detail         map[string]any `json:"detail,omitempty"`
}

// ConfigAdapter is what a service implements to take part in the `config`
// contract. The framework owns the command line and the JSON; the adapter owns
// the original program's file format.
type ConfigAdapter interface {
	// Schema describes the configuration.
	Schema() ConfigSchema
	// Read returns the current state. Secret values are filled only when
	// includeSecrets is true; SecretsSet is always filled.
	Read(includeSecrets bool) (ConfigState, error)
	// Apply makes the original configuration equal to state. It must be
	// idempotent: when nothing would change it writes nothing and returns
	// Changed=[] and Backup="".
	Apply(state ConfigState) (ConfigApplyResult, error)
	// Verify checks the connection of one profile ("" selects the default).
	Verify(ctx context.Context, profile string) (ConfigVerifyResult, error)
}

// ConfigError is an error with a machine-readable code, printed as
// {"error":{"code","message"}}. Any other error gets the code "error".
type ConfigError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error implements the error interface.
func (e *ConfigError) Error() string { return e.Code + ": " + e.Message }

// IsConfigCommand reports whether the program arguments (without the program
// name) select the `config` command rather than the MCP server.
func IsConfigCommand(args []string) bool { return len(args) > 0 && args[0] == "config" }

// ExtractFlag removes `--name value` or `--name=value` from args and returns
// the value and the remaining arguments. The value is "" when the flag is
// absent.
func ExtractFlag(args []string, name string) (string, []string) {
	flag := "--" + name
	rest := make([]string, 0, len(args))
	value := ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == flag && i+1 < len(args):
			value = args[i+1]
			i++
		case strings.HasPrefix(a, flag+"="):
			value = strings.TrimPrefix(a, flag+"=")
		default:
			rest = append(rest, a)
		}
	}
	return value, rest
}

// RunConfig runs one `config` subcommand. args are the arguments after the
// word "config" (schema|get|export|apply|verify [--profile <name>]). It prints
// one JSON document to stdout and returns the process exit code: 0 on success,
// 1 on a failure, 2 on a usage error. Secrets are read only from stdin.
func RunConfig(ctx context.Context, a ConfigAdapter, args []string, stdin io.Reader, stdout io.Writer) int {
	if len(args) == 0 {
		return configFail(stdout, 2, &ConfigError{"usage", "하위 명령이 필요합니다: schema|get|export|apply|verify"})
	}
	sub, rest := args[0], args[1:]

	var (
		out any
		err error
	)
	switch sub {
	case "schema":
		if len(rest) > 0 {
			return configFail(stdout, 2, &ConfigError{"usage", "schema는 인자를 받지 않습니다"})
		}
		s := a.Schema()
		s.Standard = ConfigStandard
		out = normalizeSchema(s)
	case "get", "export":
		if len(rest) > 0 {
			return configFail(stdout, 2, &ConfigError{"usage", sub + "는 인자를 받지 않습니다"})
		}
		var st ConfigState
		st, err = a.Read(sub == "export")
		if err == nil {
			out = normalizeState(st, sub == "export")
		}
	case "apply":
		if len(rest) > 0 {
			return configFail(stdout, 2, &ConfigError{"usage", "apply는 인자 없이 표준 입력으로 상태를 받습니다"})
		}
		var st ConfigState
		if st, err = readConfigState(stdin); err == nil {
			var res ConfigApplyResult
			if res, err = a.Apply(st); err == nil {
				if res.Changed == nil {
					res.Changed = []string{}
				}
				out = res
			}
		}
	case "verify":
		profile, left := ExtractFlag(rest, "profile")
		if len(left) > 0 {
			return configFail(stdout, 2, &ConfigError{"usage", "verify는 --profile <이름>만 받습니다"})
		}
		var res ConfigVerifyResult
		if res, err = a.Verify(ctx, profile); err == nil {
			out = res
		}
	default:
		return configFail(stdout, 2, &ConfigError{"usage", "알 수 없는 하위 명령: " + sub})
	}
	if err != nil {
		code := 1
		var ce *ConfigError
		if errors.As(err, &ce) && ce.Code == envConfigCode {
			code = 2
		}
		return configFail(stdout, code, err)
	}
	return configPrint(stdout, out)
}

func configPrint(w io.Writer, v any) int {
	b, err := json.Marshal(v)
	if err != nil {
		return configFail(w, 1, err)
	}
	if _, err := fmt.Fprintln(w, string(b)); err != nil {
		return 1
	}
	return 0
}

func configFail(w io.Writer, code int, err error) int {
	var ce *ConfigError
	if !errors.As(err, &ce) {
		ce = &ConfigError{Code: "error", Message: err.Error()}
	}
	b, _ := json.Marshal(struct {
		Error *ConfigError `json:"error"`
	}{ce})
	fmt.Fprintln(w, string(b))
	return code
}

func normalizeSchema(s ConfigSchema) ConfigSchema {
	if s.Fields == nil {
		s.Fields = []ConfigField{}
	}
	if s.Lists == nil {
		s.Lists = []ConfigList{}
	}
	for i := range s.Lists {
		if s.Lists[i].Fields == nil {
			s.Lists[i].Fields = []ConfigField{}
		}
	}
	auth := make([]ConfigAuth, len(s.Auth))
	for i, a := range s.Auth {
		if a.Fields == nil {
			a.Fields = []string{}
		}
		auth[i] = a
	}
	s.Auth = auth
	return s
}

// normalizeState makes empty collections print as [] / {} and, unless secrets
// are wanted, drops every secret value as a last defence.
func normalizeState(st ConfigState, withSecrets bool) ConfigState {
	if st.Profiles == nil {
		st.Profiles = []ConfigProfile{}
	}
	for i := range st.Profiles {
		p := &st.Profiles[i]
		if p.Values == nil {
			p.Values = map[string]string{}
		}
		if p.SecretsSet == nil {
			p.SecretsSet = []string{}
		}
		if !withSecrets {
			p.Secrets = nil
		}
	}
	for k, rows := range st.Lists {
		for i := range rows {
			if rows[i].Values == nil {
				rows[i].Values = map[string]string{}
			}
			if !withSecrets {
				rows[i].Secrets = nil
			}
		}
		st.Lists[k] = rows
	}
	return st
}

func readConfigState(r io.Reader) (ConfigState, error) {
	var st ConfigState
	data, err := io.ReadAll(io.LimitReader(r, maxConfigInput+1))
	if err != nil {
		return st, &ConfigError{"usage", "표준 입력을 읽을 수 없습니다: " + err.Error()}
	}
	if len(data) > maxConfigInput {
		return st, &ConfigError{"usage", "표준 입력이 너무 큽니다"}
	}
	if strings.TrimSpace(string(data)) == "" {
		return st, &ConfigError{"usage", "표준 입력에 상태 JSON이 필요합니다"}
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return st, &ConfigError{"usage", "표준 입력 JSON을 해석할 수 없습니다: " + err.Error()}
	}
	seen := map[string]bool{}
	defaults := 0
	for _, p := range st.Profiles {
		if strings.TrimSpace(p.Name) == "" {
			return st, &ConfigError{"invalid", "이름이 빈 프로필이 있습니다"}
		}
		if seen[p.Name] {
			return st, &ConfigError{"invalid", "프로필 이름이 겹칩니다: " + p.Name}
		}
		seen[p.Name] = true
		if p.Default {
			defaults++
		}
	}
	if defaults > 1 {
		return st, &ConfigError{"invalid", "default:true인 프로필이 둘 이상입니다"}
	}
	return st, nil
}

// BackupFile copies the file at path to <path>.bak-<YYYYMMDDHHMMSS> (mode 600)
// and returns the backup path. It returns "" without error when path does not
// exist.
func BackupFile(path string, now time.Time) (string, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("백업할 파일을 읽을 수 없습니다 (%s): %w", path, err)
	}
	backup := fmt.Sprintf("%s.bak-%s", path, now.Format("20060102150405"))
	if err := os.WriteFile(backup, raw, 0o600); err != nil {
		return "", fmt.Errorf("백업을 쓸 수 없습니다 (%s): %w", backup, err)
	}
	return backup, nil
}

// WriteFileAtomic writes data to path through a temp file in the same
// directory and a rename. An existing file keeps its mode; a new file gets
// 600, and missing parent directories are created with mode 700.
func WriteFileAtomic(path string, data []byte) error {
	mode := os.FileMode(0o600)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
