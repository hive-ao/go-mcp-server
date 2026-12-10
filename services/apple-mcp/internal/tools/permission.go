// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// PermissionStatusInput is the input for the permission_status tool.
type PermissionStatusInput struct{}

func registerPermission(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "permission_status",
		Description: "Check the Mac permissions apple-cli needs (Automation for Mail, Notes, Calendar; iCloud Drive folder access) and how to fix a denied one. " +
			"There is no account key — access is the Mac's own permission. Apps not asked yet make macOS show its allow dialog now.",
	}, bin, func(in PermissionStatusInput) []string {
		return []string{"auth", "status"}
	})
}
