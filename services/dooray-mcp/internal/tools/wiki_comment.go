// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// WikiCommentListInput is the input for the wiki_comment_list tool.
type WikiCommentListInput struct {
	climcp.ProfileInput
	PageID string `json:"page_id" jsonschema:"wiki page ID"`
	Page   int    `json:"page,omitempty" jsonschema:"page number, 0-based (default: 0)"`
	Size   int    `json:"size,omitempty" jsonschema:"page size, max 100 (default: 20)"`
}

// WikiCommentGetInput is the input for the wiki_comment_get tool.
type WikiCommentGetInput struct {
	climcp.ProfileInput
	PageID    string `json:"page_id" jsonschema:"wiki page ID"`
	CommentID string `json:"comment_id" jsonschema:"comment ID"`
}

// WikiCommentCreateInput is the input for the wiki_comment_create tool.
type WikiCommentCreateInput struct {
	climcp.ProfileInput
	PageID string `json:"page_id" jsonschema:"wiki page ID"`
	Body   string `json:"body" jsonschema:"comment content (markdown)"`
}

func registerWikiComment(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "wiki_comment_list",
		Annotations: readOnly,
		Description: "List comments on a Dooray wiki page",
	}, bin, func(in WikiCommentListInput) []string {
		args := []string{"wiki", "comment", "list", in.PageID}
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--size", in.Size)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "wiki_comment_get",
		Annotations: readOnly,
		Description: "Show a single comment on a Dooray wiki page",
	}, bin, func(in WikiCommentGetInput) []string {
		return []string{"wiki", "comment", "get", in.PageID, in.CommentID}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "wiki_comment_create",
		Description: "Post a comment on a Dooray wiki page. Goes out under the name of the token's owner for the selected profile; if unsure whose name it is, check with member_me (pass the same profile).",
	}, bin, func(in WikiCommentCreateInput) []string {
		return []string{"wiki", "comment", "create", in.PageID, "--body", in.Body}
	})
}
