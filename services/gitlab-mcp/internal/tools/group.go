// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// GroupListInput is the input for the group_list tool.
type GroupListInput struct {
	climcp.ProfileInput
	Search  string `json:"search,omitempty" jsonschema:"filter by group name"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

func registerGroup(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "group_list",
		Description: "List GitLab groups accessible to the configured token",
	}, bin, func(in GroupListInput) []string {
		args := []string{"group", "list"}
		args = appendStr(args, "--search", in.Search)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})
}
