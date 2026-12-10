// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// CommentListInput is the input for the comment_list tool.
type CommentListInput struct {
	climcp.ProfileInput
	Paging
	ID string `json:"id" jsonschema:"page ID or block ID"`
}

// CommentCreateInput is the input for the comment_create tool. Exactly one of
// page and discussion is given.
type CommentCreateInput struct {
	climcp.ProfileInput
	Text       string `json:"text" jsonschema:"comment text"`
	Page       string `json:"page,omitempty" jsonschema:"page ID to start a new comment thread on"`
	Discussion string `json:"discussion,omitempty" jsonschema:"discussion ID to reply in an existing thread"`
}

func registerComment(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "comment_list",
		Description: "List the open comments of a Notion page or block (resolved threads are not returned by the API). The integration needs the read comments capability." + sharedNote,
	}, bin, func(in CommentListInput) (call, error) {
		id, err := need("id", in.ID)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		in.Paging.apply(&f)
		return call{args: append([]string{"comment", "list"}, f...), positional: []string{id}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "comment_create",
		Description: "Post a comment on a Notion page (page) or reply in an existing discussion thread (discussion). Give one of the two. The integration needs the insert comments capability.",
	}, bin, func(in CommentCreateInput) (call, error) {
		text, err := need("text", in.Text)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		f.str("page", in.Page)
		f.str("discussion", in.Discussion)
		return call{args: append([]string{"comment", "create"}, f...), positional: []string{text}}, nil
	})
}
