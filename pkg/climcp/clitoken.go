// @author Seok Kyun. Choi.
// @since 2026-12-22
package climcp

import (
	"context"
	"encoding/json"
	"strings"
)

// CLIToken reads back the refresh token an original CLI keeps itself. A
// provider may replace the token every time it is used, and the CLI stores the
// new one outside the config file, so the configured copy goes stale.
//
// The CLI answers two commands: `auth status` with refreshTokenRotated, true
// when its token is newer than the configured one, and `auth export` with
// refresh_token. A CLI that is missing or fails means "nothing to take": the
// configured value stands, and no error carries the token.
type CLIToken struct {
	// Bin is the CLI executable; empty means there is none.
	Bin string
	// Args are global arguments of every call, such as "--config <path>".
	Args []string
	// Accept, when set, says whether an exported token may be put into the
	// profile p; builtin is the export's builtin_client.
	Accept func(p ConfigProfile, builtin bool) bool
}

// run calls one `auth` subcommand for profile ("" passes no --profile) and
// decodes its data into out.
func (c CLIToken) run(ctx context.Context, profile, sub string, out any) bool {
	if c.Bin == "" {
		return false
	}
	args := append([]string{}, c.Args...)
	if profile != "" {
		args = append(args, "--profile", profile)
	}
	data, err := Run(ctx, c.Bin, append(args, "auth", sub))
	return err == nil && json.Unmarshal(data, out) == nil
}

// Rotated reports whether the CLI says the configured token of profile is
// stale.
func (c CLIToken) Rotated(ctx context.Context, profile string) bool {
	var st struct {
		Rotated bool `json:"refreshTokenRotated"`
	}
	return c.run(ctx, profile, "status", &st) && st.Rotated
}

// newer returns the CLI's token when it should replace stored: the config has
// none, or the CLI says it is stale.
func (c CLIToken) newer(ctx context.Context, p ConfigProfile, profile, stored string) (string, bool) {
	if stored != "" && !c.Rotated(ctx, profile) {
		return "", false
	}
	var out struct {
		RefreshToken string `json:"refresh_token"`
		Builtin      bool   `json:"builtin_client"`
	}
	if !c.run(ctx, profile, "export", &out) || strings.TrimSpace(out.RefreshToken) == "" ||
		(c.Accept != nil && !c.Accept(p, out.Builtin)) {
		return "", false
	}
	return out.RefreshToken, true
}

// Export puts the CLI's tokens into the secret field key of a state read with
// its secrets (`config export`): a profile without a token, or with a stale
// one, gets the CLI's. profiles says whether the configuration has profiles;
// when it does, each one is asked for by name with --profile.
func (c CLIToken) Export(ctx context.Context, st *ConfigState, key string, profiles bool) {
	for i := range st.Profiles {
		p := &st.Profiles[i]
		name := ""
		if profiles {
			name = p.Name
		}
		token, ok := c.newer(ctx, *p, name, p.Secrets[key])
		if !ok {
			continue
		}
		if p.Secrets == nil {
			p.Secrets = map[string]string{}
		}
		p.Secrets[key] = token
		if !containsString(p.SecretsSet, key) {
			p.SecretsSet = append(p.SecretsSet, key)
		}
	}
}
