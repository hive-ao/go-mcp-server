// @author Seok Kyun. Choi.
// @since 2026-07-12
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// LabelListInput is the input for the label_list tool.
type LabelListInput struct {
	climcp.ProfileInput
	Project    string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use --group or the server's default project"`
	Group      string `json:"group,omitempty" jsonschema:"list labels across an entire group instead of a single project"`
	Search     string `json:"search,omitempty" jsonschema:"filter by label name"`
	WithCounts bool   `json:"with_counts,omitempty" jsonschema:"include open/closed issue and MR counts"`
	Page       int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage    int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

// LabelViewInput is the input for the label_view tool.
type LabelViewInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use --group or the server's default project"`
	Group   string `json:"group,omitempty" jsonschema:"look up a group-scoped label instead of a project one"`
	Name    string `json:"name" jsonschema:"label name"`
}

// LabelCreateInput is the input for the label_create tool.
type LabelCreateInput struct {
	climcp.ProfileInput
	Project     string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use --group or the server's default project"`
	Group       string `json:"group,omitempty" jsonschema:"create a group-scoped label instead of a project one"`
	Name        string `json:"name" jsonschema:"label name"`
	Color       string `json:"color" jsonschema:"label color, e.g. #FF0000"`
	Description string `json:"description,omitempty" jsonschema:"label description"`
	Priority    int    `json:"priority,omitempty" jsonschema:"priority for issue board ordering"`
}

// LabelUpdateInput is the input for the label_update tool.
type LabelUpdateInput struct {
	climcp.ProfileInput
	Project     string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use --group or the server's default project"`
	Group       string `json:"group,omitempty" jsonschema:"update a group-scoped label instead of a project one"`
	Name        string `json:"name" jsonschema:"label name to update"`
	NewName     string `json:"new_name,omitempty" jsonschema:"new label name"`
	Color       string `json:"color,omitempty" jsonschema:"new color, e.g. #FF0000"`
	Description string `json:"description,omitempty" jsonschema:"new description"`
	Priority    int    `json:"priority,omitempty" jsonschema:"new priority"`
}

func registerLabel(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "label_list",
		Description: "List GitLab labels for a project or group",
	}, bin, func(in LabelListInput) []string {
		args := []string{"label", "list"}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--group", in.Group)
		args = appendStr(args, "--search", in.Search)
		args = appendBool(args, "--with-counts", in.WithCounts)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "label_view",
		Description: "Show a GitLab label's details",
	}, bin, func(in LabelViewInput) []string {
		args := []string{"label", "view", in.Name}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--group", in.Group)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "label_create",
		Description: "Create a new GitLab label",
	}, bin, func(in LabelCreateInput) []string {
		args := []string{"label", "create", "--name", in.Name, "--color", in.Color}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--group", in.Group)
		args = appendStr(args, "--description", in.Description)
		args = appendInt(args, "--priority", in.Priority)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "label_update",
		Description: "Update an existing GitLab label",
	}, bin, func(in LabelUpdateInput) []string {
		args := []string{"label", "update", in.Name}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--group", in.Group)
		args = appendStr(args, "--new-name", in.NewName)
		args = appendStr(args, "--color", in.Color)
		args = appendStr(args, "--description", in.Description)
		args = appendInt(args, "--priority", in.Priority)
		return args
	})
}
