// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// APIInput is the input for the api tool.
type APIInput struct {
	climcp.ProfileInput
	Path   string            `json:"path" jsonschema:"API path after the host (for example users, pages/<id>, blocks/<id>/children); v1/ is added when left out"`
	Method string            `json:"method,omitempty" jsonschema:"HTTP method, default GET. POST, PUT and PATCH are closed unless the person listed them in ~/.config/hive-cli/allow.yaml (api POST ...); DELETE is never allowed"`
	Fields map[string]string `json:"fields,omitempty" jsonschema:"query string parameters as key/value pairs (for example page_size, start_cursor)"`
	Body   string            `json:"body,omitempty" jsonschema:"request body as JSON text; only for POST, PUT and PATCH"`
}

// AuthStatusInput is the input for the auth_status tool.
type AuthStatusInput struct {
	climcp.ProfileInput
}

func registerAPI(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "api",
		Description: "Call any Notion API path (https://api.notion.com/v1/<path>) and return the response as is — for what the dedicated tools do not cover. GET and HEAD run directly. POST, PUT and PATCH are closed by default — they run only if the person listed them in ~/.config/hive-cli/allow.yaml; DELETE is never allowed. Search and database queries are POSTs but have their own tools (search, database_query), which need no allow list. Use the dedicated tools first." + sharedNote,
	}, bin, func(in APIInput) (call, error) {
		path, err := need("path", in.Path)
		if err != nil {
			return call{}, err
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
		Description: "Shows whether a Notion integration token is set for the profile, where it comes from, and the bot and workspace it belongs to (one users/me call); never the token. Logging in and out is not exposed — the token is set in the person's configuration.",
	}, bin, func(in AuthStatusInput) (call, error) {
		return call{args: []string{"auth", "status"}}, nil
	})
}
