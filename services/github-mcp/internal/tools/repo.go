// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// RepoListInput is the input for the repo_list tool.
type RepoListInput struct {
	climcp.ProfileInput
	Org     string `json:"org,omitempty" jsonschema:"list an organization's repositories"`
	User    string `json:"user,omitempty" jsonschema:"list a user's repositories"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

// RepoViewInput is the input for the repo_view tool.
type RepoViewInput struct {
	climcp.ProfileInput
	Repo string `json:"repo" jsonschema:"repository in owner/repo form"`
}

// RepoCreateInput is the input for the repo_create tool.
type RepoCreateInput struct {
	climcp.ProfileInput
	Name        string `json:"name" jsonschema:"repository name"`
	Org         string `json:"org,omitempty" jsonschema:"organization to create the repository under; omit to create under the authenticated user"`
	Visibility  string `json:"visibility,omitempty" jsonschema:"public or private"`
	Description string `json:"description,omitempty" jsonschema:"repository description"`
}

// RepoUpdateInput is the input for the repo_update tool.
type RepoUpdateInput struct {
	climcp.ProfileInput
	Repo          string `json:"repo" jsonschema:"repository in owner/repo form"`
	Name          string `json:"name,omitempty" jsonschema:"new repository name"`
	Description   string `json:"description,omitempty" jsonschema:"new description"`
	Visibility    string `json:"visibility,omitempty" jsonschema:"public or private"`
	DefaultBranch string `json:"default_branch,omitempty" jsonschema:"new default branch"`
}

// RepoArchiveInput is the input for the repo_archive tool.
type RepoArchiveInput struct {
	climcp.ProfileInput
	Repo string `json:"repo" jsonschema:"repository in owner/repo form"`
}

func registerRepo(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_list",
		Description: "List GitHub repositories for an org, a user, or (if both are omitted) the authenticated user",
	}, bin, func(in RepoListInput) []string {
		args := []string{"repo", "list"}
		args = appendStr(args, "--org", in.Org)
		args = appendStr(args, "--user", in.User)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_view",
		Description: "Show a GitHub repository's details",
	}, bin, func(in RepoViewInput) []string {
		return []string{"repo", "view", in.Repo}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_create",
		Description: "Create a new GitHub repository. Applies config.yaml's repo.webhooks/protected_branches, if configured, as a side effect",
	}, bin, func(in RepoCreateInput) []string {
		args := []string{"repo", "create", in.Name}
		args = appendStr(args, "--org", in.Org)
		args = appendStr(args, "--visibility", in.Visibility)
		args = appendStr(args, "--description", in.Description)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_update",
		Description: "Update a GitHub repository's settings (only the fields provided are changed). Re-applies config.yaml's repo.webhooks/protected_branches, if configured, as a side effect",
	}, bin, func(in RepoUpdateInput) []string {
		args := []string{"repo", "update", in.Repo}
		args = appendStr(args, "--name", in.Name)
		args = appendStr(args, "--description", in.Description)
		args = appendStr(args, "--visibility", in.Visibility)
		args = appendStr(args, "--default-branch", in.DefaultBranch)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_archive",
		Description: "Archive a GitHub repository (it becomes read-only). The GitHub API cannot unarchive; a human must unarchive it in the GitHub web UI (Settings > Danger Zone)",
	}, bin, func(in RepoArchiveInput) []string {
		return []string{"repo", "archive", in.Repo}
	})
}
