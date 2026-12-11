// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// PostCommentListInput is the input for the post_comment_list tool.
type PostCommentListInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"Dooray project code"`
	ID      string `json:"id" jsonschema:"task number or post ID"`
	Page    int    `json:"page,omitempty" jsonschema:"page number, 0-based (default: 0)"`
	Size    int    `json:"size,omitempty" jsonschema:"page size, max 100 (default: 20)"`
}

// PostCommentGetInput is the input for the post_comment_get tool.
type PostCommentGetInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"Dooray project code"`
	ID      string `json:"id" jsonschema:"task number or post ID"`
	LogID   string `json:"log_id" jsonschema:"comment (log) ID"`
}

// PostCommentCreateInput is the input for the post_comment_create tool.
type PostCommentCreateInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"Dooray project code"`
	ID      string `json:"id" jsonschema:"task number or post ID"`
	Body    string `json:"body" jsonschema:"comment content (markdown)"`
}

// PostCommentDeleteInput is the input for the post_comment_delete tool.
type PostCommentDeleteInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"Dooray project code"`
	ID      string `json:"id" jsonschema:"task number or post ID"`
	LogID   string `json:"log_id" jsonschema:"comment (log) ID"`
}

func registerPostComment(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "post_comment_list",
		Annotations: readOnly,
		Description: "List comments on a Dooray task",
	}, bin, func(in PostCommentListInput) []string {
		args := []string{"post", "comment", "list", in.ID, "--project", in.Project}
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--size", in.Size)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "post_comment_get",
		Annotations: readOnly,
		Description: "Show a single comment on a Dooray task",
	}, bin, func(in PostCommentGetInput) []string {
		return []string{"post", "comment", "get", in.ID, in.LogID, "--project", in.Project}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "post_comment_create",
		Description: "Post a comment on a Dooray task. Goes out under the name of the token's owner for the selected profile; if unsure whose name it is, check with member_me (pass the same profile).",
	}, bin, func(in PostCommentCreateInput) []string {
		return []string{"post", "comment", "create", in.ID, "--body", in.Body, "--project", in.Project}
	})

	// Irreversible: dooray-cli gates this behind the shared allow-list
	// (~/.config/hive-cli/allow.yaml). MCP does not read or bypass it; a
	// refusal from the CLI is returned as-is.
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "post_comment_delete",
		Description: "Delete a comment on a Dooray task. Irreversible — blocked by default by a guard: a human must allow it in ~/.config/hive-cli/allow.yaml (dooray-cli: [post comment delete]); otherwise the CLI's refusal is returned. Use the same profile that posted the comment.",
	}, bin, func(in PostCommentDeleteInput) []string {
		// 위치 인자는 `--` 뒤로 — 값이 "-"로 시작해도 플래그로 읽히지 않는다.
		return []string{"post", "comment", "delete", "--project", in.Project, "--", in.ID, in.LogID}
	})
}
