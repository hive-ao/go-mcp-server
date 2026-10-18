// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// LabelListInput is the input for the label_list tool.
type LabelListInput struct {
	climcp.ProfileInput
	Repo    string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 50)"`
}

// LabelViewInput is the input for the label_view tool.
type LabelViewInput struct {
	climcp.ProfileInput
	Repo string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Name string `json:"name" jsonschema:"label name"`
}

// LabelCreateInput is the input for the label_create tool.
type LabelCreateInput struct {
	climcp.ProfileInput
	Repo        string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Name        string `json:"name" jsonschema:"label name"`
	Color       string `json:"color" jsonschema:"label color, 6-digit hex without '#'"`
	Description string `json:"description,omitempty" jsonschema:"label description"`
}

// LabelUpdateInput is the input for the label_update tool.
type LabelUpdateInput struct {
	climcp.ProfileInput
	Repo        string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Name        string `json:"name" jsonschema:"label name to update"`
	NewName     string `json:"new_name,omitempty" jsonschema:"new label name"`
	Color       string `json:"color,omitempty" jsonschema:"new color, 6-digit hex without '#'"`
	Description string `json:"description,omitempty" jsonschema:"new description"`
}

func registerLabel(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "label_list",
		Description: "List GitHub labels for a repository",
	}, bin, func(in LabelListInput) []string {
		args := []string{"label", "list"}
		args = appendStr(args, "--repo", in.Repo)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "label_view",
		Description: "Show a GitHub label's details",
	}, bin, func(in LabelViewInput) []string {
		args := []string{"label", "view", in.Name}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "label_create",
		Description: "Create a new GitHub label",
	}, bin, func(in LabelCreateInput) []string {
		args := []string{"label", "create", "--name", in.Name, "--color", in.Color}
		args = appendStr(args, "--repo", in.Repo)
		args = appendStr(args, "--description", in.Description)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "label_update",
		Description: "Update an existing GitHub label",
	}, bin, func(in LabelUpdateInput) []string {
		args := []string{"label", "update", in.Name}
		args = appendStr(args, "--repo", in.Repo)
		args = appendStr(args, "--new-name", in.NewName)
		args = appendStr(args, "--color", in.Color)
		args = appendStr(args, "--description", in.Description)
		return args
	})
}
