// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// GroupViewInput is the input for the group_view tool.
type GroupViewInput struct {
	ID string `json:"id" jsonschema:"consumer group ID"`
}

func registerGroup(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "group_list",
		Description: "List every Kafka consumer group, with its state and protocol type",
	}, bin, func(in struct{}) []string {
		return []string{"group", "list"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "group_view",
		Description: "Show a Kafka consumer group's members and per-partition lag. A non-existent group is not an error — it comes back with state \"Dead\" and no members",
	}, bin, func(in GroupViewInput) []string {
		return []string{"group", "view", in.ID}
	})
}
