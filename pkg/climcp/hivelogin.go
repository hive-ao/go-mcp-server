// @author Seok Kyun. Choi.
// @since 2026-12-23
package climcp

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// HiveLoginLabel names the login method that needs no key and no OAuth client:
// the CLI signs in through Hive Cloud.
const HiveLoginLabel = "구글 로그인"

// The CLI's own keys behind the Hive Cloud login.
const (
	// builtinClientKey marks a profile whose token was issued by Hive Cloud; the
	// CLI refreshes such a token through it and no other. It is not a field of
	// the schema: the adapter writes it.
	builtinClientKey = "builtin_client"
	refreshTokenKey  = "refresh_token"
	clientIDKey      = "client_id"
	clientSecretKey  = "client_secret"
	clientFileKey    = "client_secret_file"
)

// builtinTimeout bounds the question whether the login is open.
const builtinTimeout = 5 * time.Second

// LoginReadiness is what `auth builtin` of a CLI answers: whether Hive Cloud
// login is open now, for which services, and if not why ("preparing" or
// "unreachable"), and whether the login can return to another browser.
type LoginReadiness struct {
	Ready    bool     `json:"builtinClientReady"`
	Services []string `json:"readyServices"`
	Reason   string   `json:"notReadyReason"`
	// WebReturn is absent from a CLI that cannot do it.
	WebReturn bool `json:"webReturn"`
}

// HiveLoginOptions is what differs between the CLIs that sign in through Hive
// Cloud.
type HiveLoginOptions struct {
	// Args are global arguments of every CLI call, such as "--config <path>".
	Args []string
	// ClientKeys are the schema keys of the profile's own OAuth client. An
	// entry of profiles.<name> naming none of them (and no Hive Cloud login)
	// shares the default section's.
	ClientKeys []string
	// ScopeServices are the services with a consent level, the schema field
	// "scope_<service>" stored as scopes.<service>.
	ScopeServices []string
	// KeyFields are the schema keys that connect without any login (a service
	// account file); a profile with one is not marked for the login.
	KeyFields []string
	// Others are the ways of connecting besides the Hive Cloud login, listed
	// after it. A login method among them fills the refresh token too.
	Others []ConfigAuth
}

// HiveLogin is the ConfigAdapter of a CLI that signs in through Hive Cloud: the
// generic YAML adapter plus the login method with its readiness, the
// builtin_client mark of a token the login issued, and the token the CLI keeps
// (put into the profile by `config export`).
type HiveLogin struct {
	*YAMLConfig
	opts HiveLoginOptions

	once      sync.Once
	readiness LoginReadiness
}

// NewHiveLogin adds the Hive Cloud login to y, which must have a secret field
// "refresh_token" and, for the CLI calls, Bin (empty: the login is not ready
// and export has only the file's tokens).
func NewHiveLogin(y *YAMLConfig, opts HiveLoginOptions) *HiveLogin {
	h := &HiveLogin{YAMLConfig: y, opts: opts}
	declared := y.Declared
	y.Declared = func(root, entry *yaml.Node) bool {
		return UsesHiveLogin(entry) || (declared != nil && declared(root, entry))
	}
	y.Fill = h.fill
	y.Finish = h.finish
	// A token without a client of one's own is a Hive Cloud login, whether or
	// not the login is open at the moment.
	y.Covered = func(values map[string]string, key string) bool {
		return (key == clientIDKey || key == clientSecretKey) &&
			values[clientIDKey] == "" && values[refreshTokenKey] != ""
	}
	return h
}

// Readiness asks the CLI once whether the login is open. A CLI that is missing
// or failing means it is not.
func (h *HiveLogin) Readiness() LoginReadiness {
	h.once.Do(func() {
		if h.Bin == "" {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), builtinTimeout)
		defer cancel()
		data, err := Run(ctx, h.Bin, []string{"auth", "builtin"})
		var out LoginReadiness
		if err == nil && json.Unmarshal(data, &out) == nil {
			h.readiness = out
		}
	})
	return h.readiness
}

// methods lists the ways of connecting. ready is the login's readiness.
func (h *HiveLogin) methods(ready LoginReadiness) []ConfigAuth {
	token := []string{refreshTokenKey}
	login := ConfigAuth{Method: AuthLogin, Label: HiveLoginLabel, Fills: token, Ready: ready.Ready, WebReturn: ready.WebReturn}
	if ready.Ready {
		login.ReadyServices = ready.Services
	} else {
		login.NotReadyReason = ready.Reason
	}
	out := []ConfigAuth{login}
	for _, a := range h.opts.Others {
		if a.Method == AuthLogin {
			a.Fills = token
		}
		out = append(out, a)
	}
	return out
}

// Schema implements ConfigAdapter. It asks the CLI whether the login is open,
// so that running the server or reading the configuration does not.
func (h *HiveLogin) Schema() ConfigSchema {
	h.Auth = h.methods(h.Readiness())
	return h.YAMLConfig.Schema()
}

// prepare sets the methods an apply validates against. The CLI is asked only
// when a profile of st has no token yet, so that starting a server from a
// configuration with tokens needs no network.
func (h *HiveLogin) prepare(st ConfigState) {
	for _, p := range st.Profiles {
		if p.Secrets[refreshTokenKey] == "" {
			h.Auth = h.methods(h.Readiness())
			return
		}
	}
	h.Auth = h.methods(LoginReadiness{})
}

// Apply implements ConfigAdapter.
func (h *HiveLogin) Apply(st ConfigState) (ConfigApplyResult, error) {
	h.prepare(st)
	return h.YAMLConfig.Apply(st)
}

// Render implements ConfigRenderer.
func (h *HiveLogin) Render(st ConfigState) ([]byte, error) {
	h.prepare(st)
	return h.YAMLConfig.Render(st)
}

// Read implements ConfigAdapter. With secrets (config export) a profile without
// a token, or with a stale one, gets the token the CLI keeps; config get never
// calls the CLI. A token is taken only if the configuration can use it: one
// Hive Cloud issued, or one of a client the profile names.
func (h *HiveLogin) Read(includeSecrets bool) (ConfigState, error) {
	st, err := h.YAMLConfig.Read(includeSecrets)
	if err != nil || !includeSecrets {
		return st, err
	}
	token := CLIToken{Bin: h.Bin, Args: h.opts.Args, Accept: func(p ConfigProfile, builtin bool) bool {
		return builtin || slices.ContainsFunc(h.opts.ClientKeys, func(k string) bool {
			return p.Values[k] != "" || slices.Contains(p.SecretsSet, k)
		})
	}}
	alias := h.AliasName(st)
	for i := range st.Profiles {
		one := ConfigState{Profiles: st.Profiles[i : i+1]}
		// The CLI reaches the default section of an aliased profile only
		// without --profile.
		byName := alias == "" || st.Profiles[i].Name != yamlDefaultProfile
		token.Export(context.Background(), &one, refreshTokenKey, byName)
	}
	return st, nil
}

// AliasName is the name default.profile gives the profile "default" when no
// profile of that name exists, else "".
func (h *HiveLogin) AliasName(st ConfigState) string {
	if !h.AliasDefault {
		return ""
	}
	root, _, err := h.Entry(yamlDefaultProfile)
	if err != nil {
		return ""
	}
	name := YAMLScalarOf(YAMLMapGet(root, yamlDefaultProfile), h.DefaultKey)
	if name == yamlDefaultProfile {
		return ""
	}
	for _, p := range st.Profiles {
		if p.Name == name {
			return ""
		}
	}
	return name
}

// Verify implements ConfigAdapter by running the CLI's lightest read command.
func (h *HiveLogin) Verify(ctx context.Context, profile string) (ConfigVerifyResult, error) {
	if profile == yamlDefaultProfile {
		if st, err := h.YAMLConfig.Read(false); err == nil && h.AliasName(st) != "" {
			profile = ""
		}
	}
	return h.YAMLConfig.Verify(ctx, profile)
}

// The rules below mirror how the CLIs merge profiles.<name> over the default
// section: an entry that names a client uses only its own client and scopes;
// an entry without one shares the default section's. Tokens are never shared.

// UsesHiveLogin reports whether the profile entry is marked for the Hive Cloud
// login.
func UsesHiveLogin(entry *yaml.Node) bool {
	on, _ := strconv.ParseBool(YAMLScalarOf(entry, builtinClientKey))
	return on
}

// OwnsClient reports whether a profile entry names its own client, so it takes
// nothing from the default section.
func OwnsClient(entry *yaml.Node) bool {
	return YAMLScalarOf(entry, clientIDKey) != "" || YAMLScalarOf(entry, clientFileKey) != "" || UsesHiveLogin(entry)
}

// inherited is what an entry without its own client takes from the default
// section, keyed by schema field.
func (h *HiveLogin) inherited(root, entry *yaml.Node) map[string]string {
	def := YAMLMapGet(root, yamlDefaultProfile)
	out := map[string]string{}
	for _, k := range h.opts.ClientKeys {
		if v := YAMLScalarOf(def, k); v != "" {
			out[k] = v
		}
	}
	if own := YAMLMapGet(entry, "scopes"); own == nil || len(own.Content) == 0 {
		scopes := YAMLMapGet(def, "scopes")
		for _, service := range h.opts.ScopeServices {
			if v := YAMLScalarOf(scopes, service); v != "" {
				out["scope_"+service] = v
			}
		}
	}
	return out
}

func (h *HiveLogin) fill(root, entry *yaml.Node, values map[string]string) {
	if len(h.opts.ClientKeys) == 0 || OwnsClient(entry) {
		return
	}
	for k, v := range h.inherited(root, entry) {
		if values[k] == "" {
			values[k] = v
		}
	}
}

func markHiveLogin(entry *yaml.Node) {
	YAMLMapSet(entry, builtinClientKey, "true")
	YAMLMapGet(entry, builtinClientKey).Tag = "!!bool"
}

// finish keeps builtin_client and the client of each profile as the applied
// state says.
func (h *HiveLogin) finish(root, entry *yaml.Node, named bool, old, now map[string]string) {
	if now == nil {
		YAMLMapDel(entry, builtinClientKey)
		return
	}
	if entry == nil {
		return
	}
	changed := old == nil || !maps.Equal(old, now)
	newly := func(key string) bool { return now[key] != "" && (old == nil || old[key] != now[key]) }
	if now[clientIDKey] != "" {
		if newly(clientIDKey) {
			YAMLMapDel(entry, builtinClientKey)
		}
		if named && !OwnsClient(entry) {
			h.keepClient(root, entry, now)
		}
		return
	}
	if newly(clientFileKey) {
		YAMLMapDel(entry, builtinClientKey)
		return
	}
	if YAMLScalarOf(entry, clientFileKey) != "" || UsesHiveLogin(entry) {
		return
	}
	if now[refreshTokenKey] != "" {
		// A new token that comes without a client was issued by Hive Cloud.
		if newly(refreshTokenKey) {
			markHiveLogin(entry)
		}
		return
	}
	if slices.ContainsFunc(h.opts.KeyFields, func(k string) bool { return now[k] != "" }) {
		return
	}
	// An untouched default section may use a client_secret.json of the CLI's
	// own; a named entry without a client would take the default's.
	if (named || changed) && h.Readiness().Ready {
		markHiveLogin(entry)
	}
}

// keepClient writes into an entry that shared the default section's client the
// values it had, once the default section no longer gives them.
func (h *HiveLogin) keepClient(root, entry *yaml.Node, now map[string]string) {
	from := h.inherited(root, entry)
	if !slices.ContainsFunc(h.opts.ClientKeys, func(k string) bool { return from[k] != now[k] }) {
		return
	}
	for _, k := range h.opts.ClientKeys {
		if now[k] != "" {
			YAMLMapSet(entry, k, now[k])
		}
	}
	for _, service := range h.opts.ScopeServices {
		if v := strings.TrimSpace(now["scope_"+service]); v != "" {
			YAMLMapSet(YAMLMapEnsure(entry, "scopes"), service, v)
		}
	}
}
