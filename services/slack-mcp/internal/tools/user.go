// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// UserViewInput is the input for the user_view tool.
type UserViewInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"user ID"`
}

// UserListInput is the input for the user_list tool.
type UserListInput struct {
	climcp.ProfileInput
}

func registerUser(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "user_list",
		Description: "List every user in the Slack workspace",
	}, bin, func(in UserListInput) []string {
		return []string{"user", "list"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "user_view",
		Description: "Show a Slack user's details",
	}, bin, func(in UserViewInput) []string {
		return []string{"user", "view", in.ID}
	})
}
