// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// UserViewInput is the input for the user_view tool.
type UserViewInput struct {
	ID string `json:"id" jsonschema:"user ID"`
}

func registerUser(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "user_list",
		Description: "List every user in the Slack workspace",
	}, bin, func(in struct{}) []string {
		return []string{"user", "list"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "user_view",
		Description: "Show a Slack user's details",
	}, bin, func(in UserViewInput) []string {
		return []string{"user", "view", in.ID}
	})
}
