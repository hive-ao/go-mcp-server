// @author Seok Kyun. Choi.
// @since 2026-07-19
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// FolderViewInput is the input for the folder_view tool.
type FolderViewInput struct {
	UID string `json:"uid" jsonschema:"folder UID"`
}

func registerFolder(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "folder_list",
		Description: "List Grafana folders",
	}, bin, func(in struct{}) []string {
		return []string{"folder", "list"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "folder_view",
		Description: "Show a Grafana folder's details (including parent folder UID) by UID",
	}, bin, func(in FolderViewInput) []string {
		return []string{"folder", "view", in.UID}
	})
}
