// @author Seok Kyun. Choi.
// @since 2026-07-26
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type MilestoneInput struct {
	climcp.ProfileInput
	Project   string `json:"project" jsonschema:"Dooray project code"`
	ID        string `json:"id,omitempty" jsonschema:"stage ID"`
	Name      string `json:"name,omitempty" jsonschema:"stage name"`
	Status    string `json:"status,omitempty" jsonschema:"open or closed"`
	StartedAt string `json:"started_at,omitempty" jsonschema:"start date in ISO8601"`
	EndedAt   string `json:"ended_at,omitempty" jsonschema:"end date in ISO8601"`
	Page      int    `json:"page,omitempty" jsonschema:"page number, 0-based"`
	Size      int    `json:"size,omitempty" jsonschema:"page size, max 100"`
}

func registerMilestone(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{Name: "milestone_list", Annotations: readOnly, Description: "List Dooray project stages; use IDs when filtering or assigning tasks"}, bin, func(in MilestoneInput) []string {
		args := []string{"milestone", "list", "--project", in.Project}
		args = appendStr(args, "--status", in.Status)
		args = appendInt(args, "--page", in.Page)
		return appendInt(args, "--size", in.Size)
	})
	climcp.RegisterCLITool(s, &mcp.Tool{Name: "milestone_get", Annotations: readOnly, Description: "Get one Dooray project stage"}, bin, func(in MilestoneInput) []string {
		return []string{"milestone", "get", in.ID, "--project", in.Project}
	})
	climcp.RegisterCLITool(s, &mcp.Tool{Name: "milestone_create", Description: "Create a Dooray project stage"}, bin, func(in MilestoneInput) []string {
		args := []string{"milestone", "create", "--project", in.Project}
		args = appendStr(args, "--name", in.Name)
		args = appendStr(args, "--started-at", in.StartedAt)
		return appendStr(args, "--ended-at", in.EndedAt)
	})
	climcp.RegisterCLITool(s, &mcp.Tool{Name: "milestone_update", Description: "Update a Dooray project stage"}, bin, func(in MilestoneInput) []string {
		args := []string{"milestone", "update", in.ID, "--project", in.Project}
		args = appendStr(args, "--name", in.Name)
		args = appendStr(args, "--status", in.Status)
		args = appendStr(args, "--started-at", in.StartedAt)
		return appendStr(args, "--ended-at", in.EndedAt)
	})
}
