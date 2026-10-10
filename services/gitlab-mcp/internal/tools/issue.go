// @author Seok Kyun. Choi.
// @since 2026-07-12
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// IssueListInput is the input for the issue_list tool.
type IssueListInput struct {
	climcp.ProfileInput
	Project   string   `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Group     string   `json:"group,omitempty" jsonschema:"list issues across an entire group instead of a single project"`
	State     string   `json:"state,omitempty" jsonschema:"issue state: opened, closed, or all (default: opened)"`
	Assignee  string   `json:"assignee,omitempty" jsonschema:"filter by assignee username"`
	Labels    []string `json:"labels,omitempty" jsonschema:"filter by labels"`
	Milestone string   `json:"milestone,omitempty" jsonschema:"filter by milestone"`
	Search    string   `json:"search,omitempty" jsonschema:"search term for title/description"`
	Author    string   `json:"author,omitempty" jsonschema:"filter by author username"`
	Page      int      `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage   int      `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
	OrderBy   string   `json:"order_by,omitempty" jsonschema:"created_at or updated_at"`
	Sort      string   `json:"sort,omitempty" jsonschema:"asc or desc"`
}

// IssueViewInput is the input for the issue_view tool.
type IssueViewInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IID     int    `json:"iid" jsonschema:"issue IID"`
}

// IssueCreateInput is the input for the issue_create tool.
type IssueCreateInput struct {
	climcp.ProfileInput
	Project      string   `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Title        string   `json:"title" jsonschema:"issue title"`
	Description  string   `json:"description,omitempty" jsonschema:"issue description"`
	Assignees    []string `json:"assignees,omitempty" jsonschema:"assignee usernames"`
	Labels       []string `json:"labels,omitempty" jsonschema:"labels to apply"`
	MilestoneID  int      `json:"milestone_id,omitempty" jsonschema:"milestone ID"`
	Confidential bool     `json:"confidential,omitempty" jsonschema:"create as a confidential issue"`
	DueDate      string   `json:"due_date,omitempty" jsonschema:"due date (YYYY-MM-DD)"`
}

// IssueUpdateInput is the input for the issue_update tool.
type IssueUpdateInput struct {
	climcp.ProfileInput
	Project      string   `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IID          int      `json:"iid" jsonschema:"issue IID"`
	Title        string   `json:"title,omitempty" jsonschema:"new title"`
	Description  string   `json:"description,omitempty" jsonschema:"new description"`
	Assignees    []string `json:"assignees,omitempty" jsonschema:"new assignee usernames (replaces the existing set)"`
	AddLabels    []string `json:"add_labels,omitempty" jsonschema:"labels to add"`
	RemoveLabels []string `json:"remove_labels,omitempty" jsonschema:"labels to remove"`
	MilestoneID  int      `json:"milestone_id,omitempty" jsonschema:"new milestone ID"`
	Confidential *bool    `json:"confidential,omitempty" jsonschema:"change the confidential setting"`
	DueDate      string   `json:"due_date,omitempty" jsonschema:"new due date (YYYY-MM-DD)"`
}

// IssueStateInput is the input for the issue_close and issue_reopen tools.
type IssueStateInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IID     int    `json:"iid" jsonschema:"issue IID"`
}

// IssueCommentListInput is the input for the issue_comment_list tool.
type IssueCommentListInput struct {
	climcp.ProfileInput
	Project       string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IssueIID      int    `json:"issue_iid" jsonschema:"issue IID"`
	Page          int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage       int    `json:"per_page,omitempty" jsonschema:"items per page (default: 50)"`
	IncludeSystem bool   `json:"include_system,omitempty" jsonschema:"include system-generated notes"`
}

// IssueCommentCreateInput is the input for the issue_comment_create tool.
type IssueCommentCreateInput struct {
	climcp.ProfileInput
	Project  string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IssueIID int    `json:"issue_iid" jsonschema:"issue IID"`
	Body     string `json:"body" jsonschema:"comment text"`
}

// IssueCommentUpdateInput is the input for the issue_comment_update tool.
type IssueCommentUpdateInput struct {
	climcp.ProfileInput
	Project  string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IssueIID int    `json:"issue_iid" jsonschema:"issue IID"`
	NoteID   int    `json:"note_id" jsonschema:"comment (note) ID to update"`
	Body     string `json:"body" jsonschema:"new comment text"`
}

func registerIssue(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_list",
		Description: "List GitLab issues for a project or group",
	}, bin, func(in IssueListInput) []string {
		args := []string{"issue", "list"}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--group", in.Group)
		args = appendStr(args, "--state", in.State)
		args = appendStr(args, "--assignee", in.Assignee)
		args = appendStrSlice(args, "--label", in.Labels)
		args = appendStr(args, "--milestone", in.Milestone)
		args = appendStr(args, "--search", in.Search)
		args = appendStr(args, "--author", in.Author)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		args = appendStr(args, "--order-by", in.OrderBy)
		args = appendStr(args, "--sort", in.Sort)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_view",
		Description: "Show a GitLab issue's details",
	}, bin, func(in IssueViewInput) []string {
		args := []string{"issue", "view", strconv.Itoa(in.IID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_create",
		Description: "Create a new GitLab issue",
	}, bin, func(in IssueCreateInput) []string {
		args := []string{"issue", "create", "--title", in.Title}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--description", in.Description)
		args = appendStrSlice(args, "--assignee", in.Assignees)
		args = appendStrSlice(args, "--label", in.Labels)
		args = appendInt(args, "--milestone-id", in.MilestoneID)
		args = appendBool(args, "--confidential", in.Confidential)
		args = appendStr(args, "--due-date", in.DueDate)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_update",
		Description: "Update an existing GitLab issue",
	}, bin, func(in IssueUpdateInput) []string {
		args := []string{"issue", "update", strconv.Itoa(in.IID)}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--title", in.Title)
		args = appendStr(args, "--description", in.Description)
		args = appendStrSlice(args, "--assignee", in.Assignees)
		args = appendStrSlice(args, "--label", in.AddLabels)
		args = appendStrSlice(args, "--unlabel", in.RemoveLabels)
		args = appendInt(args, "--milestone-id", in.MilestoneID)
		args = appendOptBool(args, "--confidential", in.Confidential)
		args = appendStr(args, "--due-date", in.DueDate)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_close",
		Description: "Close a GitLab issue (reversible via issue_reopen)",
	}, bin, func(in IssueStateInput) []string {
		args := []string{"issue", "close", strconv.Itoa(in.IID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_reopen",
		Description: "Reopen a closed GitLab issue",
	}, bin, func(in IssueStateInput) []string {
		args := []string{"issue", "reopen", strconv.Itoa(in.IID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_comment_list",
		Description: "List comments on a GitLab issue",
	}, bin, func(in IssueCommentListInput) []string {
		args := []string{"issue", "comment", "list", strconv.Itoa(in.IssueIID)}
		args = appendStr(args, "--project", in.Project)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		args = appendBool(args, "--system", in.IncludeSystem)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_comment_create",
		Description: "Post a comment on a GitLab issue",
	}, bin, func(in IssueCommentCreateInput) []string {
		args := []string{"issue", "comment", "create", strconv.Itoa(in.IssueIID), "--body", in.Body}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_comment_update",
		Description: "Update an existing comment on a GitLab issue",
	}, bin, func(in IssueCommentUpdateInput) []string {
		args := []string{"issue", "comment", "update", strconv.Itoa(in.IssueIID), strconv.Itoa(in.NoteID), "--body", in.Body}
		return appendStr(args, "--project", in.Project)
	})
}
