// @author Seok Kyun. Choi.
// @since 2026-07-16
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TagListInput is the input for the tag_list tool.
type TagListInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"Dooray project code"`
	Page    int    `json:"page,omitempty" jsonschema:"page number, 0-based (default: 0)"`
	Size    int    `json:"size,omitempty" jsonschema:"page size, max 100 (default: 20)"`
}

// TagGetInput is the input for the tag_get tool.
type TagGetInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"Dooray project code"`
	TagID   string `json:"tag_id" jsonschema:"tag ID"`
}

// TagCreateInput is the input for the tag_create tool.
type TagCreateInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"Dooray project code"`
	Name    string `json:"name" jsonschema:"tag name (\"group:tag\" format creates a group tag)"`
	Color   string `json:"color,omitempty" jsonschema:"tag color (hex, e.g. ffffff)"`
}

// TagGroupUpdateInput is the input for the tag_group_update tool.
type TagGroupUpdateInput struct {
	climcp.ProfileInput
	Project   string `json:"project" jsonschema:"Dooray project code"`
	GroupID   string `json:"group_id" jsonschema:"tag group ID (surfaced by tag_list as groupId)"`
	Mandatory *bool  `json:"mandatory,omitempty" jsonschema:"require a tag from this group on posts"`
	SelectOne *bool  `json:"select_one,omitempty" jsonschema:"allow only one tag from this group to be selected"`
}

// PostTagSetInput is the input for the post_tag_set tool.
type PostTagSetInput struct {
	climcp.ProfileInput
	Project string   `json:"project" jsonschema:"Dooray project code"`
	ID      string   `json:"id" jsonschema:"task number or post ID"`
	TagIDs  []string `json:"tag_ids" jsonschema:"tag IDs to set — replaces all existing tags on the task, the Dooray API has no partial add/remove"`
}

func registerTag(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "tag_list",
		Annotations: readOnly,
		Description: "List a Dooray project's tags — use this to discover tag/group IDs for tag_get, post_tag_set, and tag_group_update",
	}, bin, func(in TagListInput) []string {
		args := []string{"tag", "list", "--project", in.Project}
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--size", in.Size)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "tag_get",
		Annotations: readOnly,
		Description: "Show a Dooray tag's details",
	}, bin, func(in TagGetInput) []string {
		return []string{"tag", "get", in.TagID, "--project", in.Project}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "tag_create",
		Description: "Create a new Dooray project tag",
	}, bin, func(in TagCreateInput) []string {
		args := []string{"tag", "create", "--project", in.Project, "--name", in.Name}
		return appendStr(args, "--color", in.Color)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "tag_group_update",
		Description: "Change a Dooray tag group's mandatory/select-one setting (the only mutable property of an existing tag — names/colors cannot be changed, the API has no endpoint for it)",
	}, bin, func(in TagGroupUpdateInput) []string {
		args := []string{"tag", "group", "update", in.GroupID, "--project", in.Project}
		args = appendOptBool(args, "--mandatory", in.Mandatory)
		args = appendOptBool(args, "--select-one", in.SelectOne)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "post_tag_set",
		Description: "Set a Dooray task's tags (replaces all existing tags — the API has no partial add/remove)",
	}, bin, func(in PostTagSetInput) []string {
		args := []string{"post", "tag", "set", in.ID, "--project", in.Project}
		return appendStrSlice(args, "--tag", in.TagIDs)
	})
}
