// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// APIInput is the input for the api tool.
type APIInput struct {
	Path   string            `json:"path" jsonschema:"API path after /res/v1 (for example web/search or news/search)"`
	Method string            `json:"method,omitempty" jsonschema:"HTTP method, default GET. POST, PUT and PATCH are closed unless the person listed them in ~/.config/hive-cli/allow.yaml (api POST ...); DELETE is never allowed"`
	Fields map[string]string `json:"fields,omitempty" jsonschema:"query string parameters as key/value pairs (for example q, count, country)"`
	Body   string            `json:"body,omitempty" jsonschema:"request body as JSON text; only for POST, PUT and PATCH"`
}

// AuthStatusInput is the input for the auth_status tool.
type AuthStatusInput struct {
	Verify bool `json:"verify,omitempty" jsonschema:"also make one API call to check the token (spends one call of the plan's quota)"`
}

func registerAPI(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "api",
		Description: "Call any Brave Search API path (https://api.search.brave.com/res/v1/<path>) and return the response as is. GET and HEAD run directly. POST, PUT and PATCH are closed by default — they run only if the person listed them in ~/.config/hive-cli/allow.yaml; DELETE is never allowed. The Brave Search API has no write endpoints, so use the dedicated tools first." + rateLimitNote,
	}, bin, func(in APIInput) (call, error) {
		path := strings.TrimSpace(in.Path)
		if path == "" {
			return call{}, errors.New("path가 비어 있습니다")
		}
		f := flags{}
		f.str("method", strings.ToUpper(in.Method))
		f.fields(in.Fields)
		return call{args: append([]string{"api"}, f...), positional: []string{path}, body: []byte(in.Body)}, nil
	})
}

func registerAuth(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "auth_status",
		Description: "Shows whether a Brave Search API token is set, where it comes from (env, config-data or file) and its last four characters; never the whole token. verify=true makes one API call to check it. Logging in and out is not exposed — the token is set in the person's configuration.",
	}, bin, func(in AuthStatusInput) (call, error) {
		f := flags{}
		f.on("verify", in.Verify)
		return call{args: append([]string{"auth", "status"}, f...)}, nil
	})
}
