// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"strconv"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// IssueListInput is the input for the issue_list tool.
type IssueListInput struct {
	climcp.ProfileInput
	Repo      string   `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	State     string   `json:"state,omitempty" jsonschema:"issue state: open, closed, or all (default: open)"`
	Assignee  string   `json:"assignee,omitempty" jsonschema:"filter by assignee username"`
	Labels    []string `json:"labels,omitempty" jsonschema:"filter by labels"`
	Milestone string   `json:"milestone,omitempty" jsonschema:"filter by milestone (number, '*', or 'none')"`
	Creator   string   `json:"creator,omitempty" jsonschema:"filter by author username"`
	Page      int      `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage   int      `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
	Sort      string   `json:"sort,omitempty" jsonschema:"created, updated, or comments"`
	Direction string   `json:"direction,omitempty" jsonschema:"asc or desc"`
}

// IssueViewInput is the input for the issue_view tool.
type IssueViewInput struct {
	climcp.ProfileInput
	Repo   string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number int    `json:"number" jsonschema:"issue number"`
}

// IssueCreateInput is the input for the issue_create tool.
type IssueCreateInput struct {
	climcp.ProfileInput
	Repo      string   `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Title     string   `json:"title" jsonschema:"issue title"`
	Body      string   `json:"body,omitempty" jsonschema:"issue body"`
	Assignees []string `json:"assignees,omitempty" jsonschema:"assignee usernames"`
	Labels    []string `json:"labels,omitempty" jsonschema:"labels to apply"`
	Milestone int      `json:"milestone,omitempty" jsonschema:"milestone number"`
}

// IssueUpdateInput is the input for the issue_update tool.
type IssueUpdateInput struct {
	climcp.ProfileInput
	Repo      string   `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number    int      `json:"number" jsonschema:"issue number"`
	Title     string   `json:"title,omitempty" jsonschema:"new title"`
	Body      string   `json:"body,omitempty" jsonschema:"new body"`
	Assignees []string `json:"assignees,omitempty" jsonschema:"new assignee usernames (replaces the existing set)"`
	Labels    []string `json:"labels,omitempty" jsonschema:"new labels (replaces the existing set)"`
	Milestone int      `json:"milestone,omitempty" jsonschema:"new milestone number"`
}

// IssueStateInput is the input for the issue_close and issue_reopen tools.
type IssueStateInput struct {
	climcp.ProfileInput
	Repo   string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number int    `json:"number" jsonschema:"issue number"`
}

// IssueCommentListInput is the input for the issue_comment_list tool.
type IssueCommentListInput struct {
	climcp.ProfileInput
	Repo    string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number  int    `json:"number" jsonschema:"issue number"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page (default: 50)"`
}

// IssueCommentCreateInput is the input for the issue_comment_create tool.
type IssueCommentCreateInput struct {
	climcp.ProfileInput
	Repo   string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number int    `json:"number" jsonschema:"issue number"`
	Body   string `json:"body" jsonschema:"comment body"`
}

// IssueCommentUpdateInput is the input for the issue_comment_update tool.
type IssueCommentUpdateInput struct {
	climcp.ProfileInput
	Repo      string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number    int    `json:"number" jsonschema:"issue number (contextual only — the comment is looked up by comment_id)"`
	CommentID int64  `json:"comment_id" jsonschema:"comment ID to update"`
	Body      string `json:"body" jsonschema:"new comment body"`
}

func registerIssue(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_list",
		Description: "List GitHub issues for a repository",
	}, bin, func(in IssueListInput) []string {
		args := []string{"issue", "list"}
		args = appendStr(args, "--repo", in.Repo)
		args = appendStr(args, "--state", in.State)
		args = appendStr(args, "--assignee", in.Assignee)
		args = appendStrSlice(args, "--label", in.Labels)
		args = appendStr(args, "--milestone", in.Milestone)
		args = appendStr(args, "--creator", in.Creator)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		args = appendStr(args, "--sort", in.Sort)
		args = appendStr(args, "--direction", in.Direction)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_view",
		Description: "Show a GitHub issue's details",
	}, bin, func(in IssueViewInput) []string {
		args := []string{"issue", "view", strconv.Itoa(in.Number)}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_create",
		Description: "Create a new GitHub issue",
	}, bin, func(in IssueCreateInput) []string {
		args := []string{"issue", "create", "--title", in.Title}
		args = appendStr(args, "--repo", in.Repo)
		args = appendStr(args, "--body", in.Body)
		args = appendStrSlice(args, "--assignee", in.Assignees)
		args = appendStrSlice(args, "--label", in.Labels)
		args = appendInt(args, "--milestone", in.Milestone)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_update",
		Description: "Update an existing GitHub issue",
	}, bin, func(in IssueUpdateInput) []string {
		args := []string{"issue", "update", strconv.Itoa(in.Number)}
		args = appendStr(args, "--repo", in.Repo)
		args = appendStr(args, "--title", in.Title)
		args = appendStr(args, "--body", in.Body)
		args = appendStrSlice(args, "--assignee", in.Assignees)
		args = appendStrSlice(args, "--label", in.Labels)
		args = appendInt(args, "--milestone", in.Milestone)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_close",
		Description: "Close a GitHub issue (reversible via issue_reopen)",
	}, bin, func(in IssueStateInput) []string {
		args := []string{"issue", "close", strconv.Itoa(in.Number)}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_reopen",
		Description: "Reopen a closed GitHub issue",
	}, bin, func(in IssueStateInput) []string {
		args := []string{"issue", "reopen", strconv.Itoa(in.Number)}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_comment_list",
		Description: "List comments on a GitHub issue",
	}, bin, func(in IssueCommentListInput) []string {
		args := []string{"issue", "comment", "list", strconv.Itoa(in.Number)}
		args = appendStr(args, "--repo", in.Repo)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_comment_create",
		Description: "Post a comment on a GitHub issue",
	}, bin, func(in IssueCommentCreateInput) []string {
		args := []string{"issue", "comment", "create", strconv.Itoa(in.Number), "--body", in.Body}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_comment_update",
		Description: "Update an existing comment on a GitHub issue",
	}, bin, func(in IssueCommentUpdateInput) []string {
		args := []string{"issue", "comment", "update", strconv.Itoa(in.Number), strconv.FormatInt(in.CommentID, 10), "--body", in.Body}
		return appendStr(args, "--repo", in.Repo)
	})
}
