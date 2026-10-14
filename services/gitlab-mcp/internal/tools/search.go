// @author Seok Kyun. Choi.
// @since 2026-07-26
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// SearchInput is the input for the search_issues/search_mrs/search_commits/
// search_projects tools.
type SearchInput struct {
	climcp.ProfileInput
	Query   string `json:"query" jsonschema:"search query"`
	Project string `json:"project,omitempty" jsonschema:"scope the search to this project (group/project); omit for group or global scope"`
	Group   string `json:"group,omitempty" jsonschema:"scope the search to this group; ignored if project is set"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

func registerSearch(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "search_issues",
		Description: "Search GitLab issues by keyword. Omit project and group for a global search",
	}, bin, func(in SearchInput) []string {
		args := []string{"search", "issues", in.Query}
		return searchScopeArgs(args, in)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "search_mrs",
		Description: "Search GitLab merge requests by keyword. Omit project and group for a global search",
	}, bin, func(in SearchInput) []string {
		args := []string{"search", "mrs", in.Query}
		return searchScopeArgs(args, in)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "search_commits",
		Description: "Search GitLab commits by keyword. Requires project or group — GitLab has no global commit search",
	}, bin, func(in SearchInput) []string {
		args := []string{"search", "commits", in.Query}
		return searchScopeArgs(args, in)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "search_projects",
		Description: "Search GitLab projects by keyword. Omit group for a global search",
	}, bin, func(in SearchInput) []string {
		args := []string{"search", "projects", in.Query}
		return searchScopeArgs(args, in)
	})
}

func searchScopeArgs(args []string, in SearchInput) []string {
	args = appendStr(args, "--project", in.Project)
	args = appendStr(args, "--group", in.Group)
	args = appendInt(args, "--page", in.Page)
	args = appendInt(args, "--per-page", in.PerPage)
	return args
}
