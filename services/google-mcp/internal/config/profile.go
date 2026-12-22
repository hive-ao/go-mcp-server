// @author Seok Kyun. Choi.
// @since 2026-12-22
package config

import (
	"maps"
	"strconv"
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"gopkg.in/yaml.v3"
)

// builtinKey is google-cli's key that makes a profile sign in with the shared
// app built into the CLI. It is not a field of the schema: the adapter writes
// it for a profile without its own client.
const builtinKey = "builtin_client"

// The rules below mirror how google-cli merges profiles.<name> over the
// default section: an entry that names a client uses only its own client and
// scopes; an entry without one shares the default section's. Tokens are never
// shared.

func usesBuiltin(entry *yaml.Node) bool {
	on, _ := strconv.ParseBool(climcp.YAMLScalarOf(entry, builtinKey))
	return on
}

func ownsClient(entry *yaml.Node) bool {
	return climcp.YAMLScalarOf(entry, "client_id") != "" ||
		climcp.YAMLScalarOf(entry, "client_secret_file") != "" || usesBuiltin(entry)
}

// inherited is what an entry without its own client takes from the default
// section, keyed by schema field.
func inherited(root, entry *yaml.Node) map[string]string {
	def := climcp.YAMLMapGet(root, "default")
	out := map[string]string{}
	for _, k := range []string{"client_id", "client_secret"} {
		if v := climcp.YAMLScalarOf(def, k); v != "" {
			out[k] = v
		}
	}
	if own := climcp.YAMLMapGet(entry, "scopes"); own == nil || len(own.Content) == 0 {
		scopes := climcp.YAMLMapGet(def, "scopes")
		for _, service := range services {
			if v := climcp.YAMLScalarOf(scopes, service); v != "" {
				out["scope_"+service] = v
			}
		}
	}
	return out
}

func fillProfile(root, entry *yaml.Node, values map[string]string) {
	if ownsClient(entry) {
		return
	}
	for k, v := range inherited(root, entry) {
		if values[k] == "" {
			values[k] = v
		}
	}
}

func setBuiltin(entry *yaml.Node) {
	climcp.YAMLMapSet(entry, builtinKey, "true")
	climcp.YAMLMapGet(entry, builtinKey).Tag = "!!bool"
}

// finishProfile keeps builtin_client and the client of each profile as the
// applied state says. builtin reports whether the shared app can be used.
func finishProfile(builtin func() bool) func(root, entry *yaml.Node, named bool, old, now map[string]string) {
	return func(root, entry *yaml.Node, named bool, old, now map[string]string) {
		if now == nil {
			climcp.YAMLMapDel(entry, builtinKey)
			return
		}
		if entry == nil {
			return
		}
		changed := old == nil || !maps.Equal(old, now)
		if now["client_id"] != "" {
			if old == nil || old["client_id"] != now["client_id"] {
				climcp.YAMLMapDel(entry, builtinKey)
			}
			if named && !ownsClient(entry) {
				keepClient(root, entry, now)
			}
			return
		}
		if climcp.YAMLScalarOf(entry, "client_secret_file") != "" || usesBuiltin(entry) || !builtin() {
			return
		}
		// An untouched default section may use a client_secret.json of the CLI's
		// own; a named entry without a client would take the default's.
		if named || changed {
			setBuiltin(entry)
		}
	}
}

// keepClient writes into an entry that shared the default section's client the
// values it had, once the default section no longer gives them.
func keepClient(root, entry *yaml.Node, now map[string]string) {
	from := inherited(root, entry)
	if from["client_id"] == now["client_id"] && from["client_secret"] == now["client_secret"] {
		return
	}
	climcp.YAMLMapSet(entry, "client_id", now["client_id"])
	if now["client_secret"] != "" {
		climcp.YAMLMapSet(entry, "client_secret", now["client_secret"])
	}
	for _, service := range services {
		if v := strings.TrimSpace(now["scope_"+service]); v != "" {
			climcp.YAMLMapSet(climcp.YAMLMapEnsure(entry, "scopes"), service, v)
		}
	}
}
