// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// CommentListInput is the input for the comment_list tool.
type CommentListInput struct {
	climcp.ProfileInput
	Project       string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	MRIID         int    `json:"mr_iid" jsonschema:"merge request IID"`
	Page          int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage       int    `json:"per_page,omitempty" jsonschema:"items per page (default: 50)"`
	IncludeSystem bool   `json:"include_system,omitempty" jsonschema:"include system-generated notes"`
}

// CommentCreateInput is the input for the comment_create tool.
type CommentCreateInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	MRIID   int    `json:"mr_iid" jsonschema:"merge request IID"`
	Body    string `json:"body" jsonschema:"comment text"`
}

// CommentUpdateInput is the input for the comment_update tool.
type CommentUpdateInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	MRIID   int    `json:"mr_iid" jsonschema:"merge request IID"`
	NoteID  int    `json:"note_id" jsonschema:"comment (note) ID to update"`
	Body    string `json:"body" jsonschema:"new comment text"`
}

func registerComment(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "comment_list",
		Description: "List comments on a GitLab merge request",
	}, bin, func(in CommentListInput) []string {
		args := []string{"comment", "list", strconv.Itoa(in.MRIID)}
		args = appendStr(args, "--project", in.Project)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		args = appendBool(args, "--system", in.IncludeSystem)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "comment_create",
		Description: "Post a comment on a GitLab merge request",
	}, bin, func(in CommentCreateInput) []string {
		args := []string{"comment", "create", strconv.Itoa(in.MRIID), "--body", in.Body}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "comment_update",
		Description: "Update an existing comment on a GitLab merge request",
	}, bin, func(in CommentUpdateInput) []string {
		args := []string{"comment", "update", strconv.Itoa(in.MRIID), strconv.Itoa(in.NoteID), "--body", in.Body}
		return appendStr(args, "--project", in.Project)
	})
}
