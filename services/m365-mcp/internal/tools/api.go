// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"context"
	"fmt"
	"strings"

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

// apiArgs validates the caller-controlled parts of an api call so they cannot
// be read as m365-cli flags: path and query entries must not start with "-",
// and the method must be one the tool offers.
func apiArgs(path string, query []string) ([]string, error) {
	if path == "" || strings.HasPrefix(path, "-") {
		return nil, fmt.Errorf("path는 비어 있거나 '-'로 시작할 수 없습니다")
	}
	args := []string{"api", path}
	for _, q := range query {
		if strings.HasPrefix(q, "-") {
			return nil, fmt.Errorf("query 항목은 '-'로 시작할 수 없습니다: %q", q)
		}
		args = append(args, "-f", q)
	}
	return args, nil
}

func toolError(err error) *mcp.CallToolResult {
	res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}
	res.SetError(err)
	return res
}

func textResult(data []byte) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}
}

func registerAPI(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{Name: "auth_status", Description: "Show the sign-in state (client ID, tenant, whether a token exists). No network call and no token values. Signing in (m365-cli auth login) needs a browser, so a person does it"}, bin,
		func(AuthStatusInput) []string { return []string{"auth", "status"} })

	mcp.AddTool(s, &mcp.Tool{Name: "api_get", Description: "Call the Microsoft Graph v1.0 REST API with GET (escape hatch for what the other tools do not cover); returns the JSON response"},
		func(ctx context.Context, _ *mcp.CallToolRequest, in APIGetInput) (*mcp.CallToolResult, any, error) {
			args, err := apiArgs(in.Path, in.Query)
			if err != nil {
				return toolError(err), nil, nil
			}
			data, err := climcp.Run(ctx, bin, args)
			if err != nil {
				return toolError(err), nil, nil
			}
			return textResult(data), nil, nil
		})

	mcp.AddTool(s, &mcp.Tool{Name: "api_write", Description: "Call the Microsoft Graph v1.0 REST API with POST, PUT or PATCH. DELETE is never offered." + blocked + " The allow list entry is `api <METHOD>`."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in APIWriteInput) (*mcp.CallToolResult, any, error) {
			method := strings.ToUpper(strings.TrimSpace(in.Method))
			if method != "POST" && method != "PUT" && method != "PATCH" {
				return toolError(fmt.Errorf("method는 POST, PUT, PATCH 중 하나여야 합니다 (DELETE는 열지 않는다): %q", in.Method)), nil, nil
			}
			args, err := apiArgs(in.Path, in.Query)
			if err != nil {
				return toolError(err), nil, nil
			}
			args = append(args, "-X", method, "--input")
			data, err := climcp.RunWithTempFile(ctx, bin, args, in.Body)
			if err != nil {
				return toolError(err), nil, nil
			}
			return textResult(data), nil, nil
		})
}
