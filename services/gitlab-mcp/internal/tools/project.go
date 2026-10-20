// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// ProjectListInput is the input for the project_list tool.
type ProjectListInput struct {
	climcp.ProfileInput
	Group            string `json:"group,omitempty" jsonschema:"group path to list projects from; omit to use the server's default group"`
	IncludeSubgroups *bool  `json:"include_subgroups,omitempty" jsonschema:"include projects from subgroups (default: true)"`
	Search           string `json:"search,omitempty" jsonschema:"filter by project name"`
	Page             int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage          int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

// ProjectViewInput is the input for the project_view tool.
type ProjectViewInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"GitLab project path (group/project)"`
}

func registerProject(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_list",
		Description: "List GitLab projects in a group",
	}, bin, func(in ProjectListInput) []string {
		args := []string{"project", "list"}
		if in.Group != "" {
			args = append(args, in.Group)
		}
		args = appendOptBool(args, "--include-subgroups", in.IncludeSubgroups)
		args = appendStr(args, "--search", in.Search)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_view",
		Description: "Show a GitLab project's details",
	}, bin, func(in ProjectViewInput) []string {
		return []string{"project", "view", in.Project}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_archive",
		Description: "Archive a GitLab project (makes it read-only; reversible with project_unarchive)",
	}, bin, func(in ProjectViewInput) []string {
		return []string{"project", "archive", in.Project}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_unarchive",
		Description: "Unarchive a GitLab project (restores write access)",
	}, bin, func(in ProjectViewInput) []string {
		return []string{"project", "unarchive", in.Project}
	})
}
