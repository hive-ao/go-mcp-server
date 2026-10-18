// @author Seok Kyun. Choi.
// @since 2026-07-19
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// FolderViewInput is the input for the folder_view tool.
type FolderViewInput struct {
	climcp.ProfileInput
	UID string `json:"uid" jsonschema:"folder UID"`
}

// FolderListInput is the input for the folder_list tool.
type FolderListInput struct {
	climcp.ProfileInput
}

func registerFolder(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "folder_list",
		Description: "List Grafana folders",
	}, bin, func(in FolderListInput) []string {
		return []string{"folder", "list"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "folder_view",
		Description: "Show a Grafana folder's details (including parent folder UID) by UID",
	}, bin, func(in FolderViewInput) []string {
		return []string{"folder", "view", in.UID}
	})
}
