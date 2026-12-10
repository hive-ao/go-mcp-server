// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// AuthStatusInput is the input for auth_status.
type AuthStatusInput struct{}

// APIGetInput is the input for api_get.
type APIGetInput struct {
	Path  string   `json:"path" jsonschema:"Graph v1.0 path after /v1.0, e.g. me/messages"`
	Query []string `json:"query,omitempty" jsonschema:"query string entries as key=value, e.g. $top=5"`
}

// APIWriteInput is the input for api_write.
type APIWriteInput struct {
	Method string   `json:"method" jsonschema:"POST | PUT | PATCH"`
	Path   string   `json:"path" jsonschema:"Graph v1.0 path after /v1.0"`
	Query  []string `json:"query,omitempty" jsonschema:"query string entries as key=value"`
	Body   string   `json:"body,omitempty" jsonschema:"request body (JSON text)"`
}

func registerAPI(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{Name: "auth_status", Description: "Show the sign-in state (client ID, tenant, whether a token exists). No network call and no token values. Signing in (m365-cli auth login) needs a browser, so a person does it"}, bin,
		func(AuthStatusInput) []string { return []string{"auth", "status"} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "api_get", Description: "Call the Microsoft Graph v1.0 REST API with GET (escape hatch for what the other tools do not cover); returns the JSON response"}, bin,
		func(in APIGetInput) []string {
			return appendEach([]string{"api", in.Path}, "-f", in.Query)
		})

	climcp.RegisterCLIToolWithTempFile(s, &mcp.Tool{Name: "api_write", Description: "Call the Microsoft Graph v1.0 REST API with POST, PUT or PATCH. DELETE is never offered." + blocked + " The allow list entry is `api <METHOD>`."}, bin,
		func(in APIWriteInput) []string {
			args := appendEach([]string{"api", in.Path, "-X", in.Method}, "-f", in.Query)
			return append(args, "--input")
		},
		func(in APIWriteInput) string { return in.Body })
}
