// @author Seok Kyun. Choi.
// @since 2026-07-26
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// MilestoneListInput is the input for the milestone_list tool.
type MilestoneListInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	State   string `json:"state,omitempty" jsonschema:"filter by state: active or closed"`
	Search  string `json:"search,omitempty" jsonschema:"search by title/description"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

// MilestoneViewInput is the input for the milestone_view tool.
type MilestoneViewInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	ID      int    `json:"id" jsonschema:"milestone ID"`
}

// MilestoneCreateInput is the input for the milestone_create tool.
type MilestoneCreateInput struct {
	climcp.ProfileInput
	Project     string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Title       string `json:"title" jsonschema:"milestone title"`
	Description string `json:"description,omitempty" jsonschema:"milestone description"`
	StartDate   string `json:"start_date,omitempty" jsonschema:"start date, YYYY-MM-DD"`
	DueDate     string `json:"due_date,omitempty" jsonschema:"due date, YYYY-MM-DD"`
}

// MilestoneUpdateInput is the input for the milestone_update tool.
type MilestoneUpdateInput struct {
	climcp.ProfileInput
	Project     string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	ID          int    `json:"id" jsonschema:"milestone ID"`
	Title       string `json:"title,omitempty" jsonschema:"new title"`
	Description string `json:"description,omitempty" jsonschema:"new description"`
	StartDate   string `json:"start_date,omitempty" jsonschema:"new start date, YYYY-MM-DD"`
	DueDate     string `json:"due_date,omitempty" jsonschema:"new due date, YYYY-MM-DD"`
	State       string `json:"state,omitempty" jsonschema:"close or activate — there is no delete, close instead"`
}

func registerMilestone(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "milestone_list",
		Description: "List GitLab project milestones",
	}, bin, func(in MilestoneListInput) []string {
		args := []string{"milestone", "list"}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--state", in.State)
		args = appendStr(args, "--search", in.Search)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "milestone_view",
		Description: "Show a GitLab milestone's details",
	}, bin, func(in MilestoneViewInput) []string {
		args := []string{"milestone", "view", strconv.Itoa(in.ID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "milestone_create",
		Description: "Create a new GitLab milestone",
	}, bin, func(in MilestoneCreateInput) []string {
		args := []string{"milestone", "create", "--title", in.Title}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--description", in.Description)
		args = appendStr(args, "--start-date", in.StartDate)
		args = appendStr(args, "--due-date", in.DueDate)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "milestone_update",
		Description: "Update a GitLab milestone (use state=close to close it — there is no delete)",
	}, bin, func(in MilestoneUpdateInput) []string {
		args := []string{"milestone", "update", strconv.Itoa(in.ID)}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--title", in.Title)
		args = appendStr(args, "--description", in.Description)
		args = appendStr(args, "--start-date", in.StartDate)
		args = appendStr(args, "--due-date", in.DueDate)
		args = appendStr(args, "--state", in.State)
		return args
	})
}
