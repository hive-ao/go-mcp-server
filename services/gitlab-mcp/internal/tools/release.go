// @author Seok Kyun. Choi.
// @since 2026-07-26
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// ReleaseListInput is the input for the release_list tool.
type ReleaseListInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	OrderBy string `json:"order_by,omitempty" jsonschema:"released_at or created_at"`
	Sort    string `json:"sort,omitempty" jsonschema:"asc or desc"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

// ReleaseViewInput is the input for the release_view tool.
type ReleaseViewInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Tag     string `json:"tag" jsonschema:"release tag name"`
}

// ReleaseCreateInput is the input for the release_create tool.
type ReleaseCreateInput struct {
	climcp.ProfileInput
	Project     string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Tag         string `json:"tag" jsonschema:"release tag name. If this tag does not already exist, GitLab creates it automatically from ref as a side effect — pass an existing tag to avoid this"`
	Name        string `json:"name,omitempty" jsonschema:"release name (default: same as tag)"`
	Description string `json:"description,omitempty" jsonschema:"release description"`
	Ref         string `json:"ref,omitempty" jsonschema:"branch/SHA to create the tag from, when the tag does not yet exist (default: the project's default branch)"`
}

// ReleaseUpdateInput is the input for the release_update tool.
type ReleaseUpdateInput struct {
	climcp.ProfileInput
	Project     string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Tag         string `json:"tag" jsonschema:"release tag name"`
	Name        string `json:"name,omitempty" jsonschema:"new release name"`
	Description string `json:"description,omitempty" jsonschema:"new release description"`
}

func registerRelease(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "release_list",
		Description: "List GitLab releases for a project",
	}, bin, func(in ReleaseListInput) []string {
		args := []string{"release", "list"}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--order-by", in.OrderBy)
		args = appendStr(args, "--sort", in.Sort)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "release_view",
		Description: "Show a GitLab release's details",
	}, bin, func(in ReleaseViewInput) []string {
		args := []string{"release", "view", in.Tag}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "release_create",
		Description: "Create a GitLab release. If the tag does not exist, GitLab auto-creates it from ref as a side effect",
	}, bin, func(in ReleaseCreateInput) []string {
		args := []string{"release", "create", in.Tag}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--name", in.Name)
		args = appendStr(args, "--description", in.Description)
		args = appendStr(args, "--ref", in.Ref)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "release_update",
		Description: "Update a GitLab release's name/description",
	}, bin, func(in ReleaseUpdateInput) []string {
		args := []string{"release", "update", in.Tag}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--name", in.Name)
		args = appendStr(args, "--description", in.Description)
		return args
	})
}
