// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

func registerMember(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "member_me",
		Description: "Show the caller's own Dooray member info (does not require Admin API)",
	}, bin, func(in struct{}) []string {
		return []string{"member", "me"}
	})
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "member_project_list",
		Description: "List project members and their organization member IDs for task assignee/reference selection",
	}, bin, func(in WorkflowListInput) []string {
		return []string{"member", "project-list", "--project", in.Project}
	})
}
