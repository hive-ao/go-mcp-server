// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// PRListInput is the input for the pr_list tool.
type PRListInput struct {
	climcp.ProfileInput
	Repo      string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	State     string `json:"state,omitempty" jsonschema:"PR state: open, closed, or all (default: open)"`
	Head      string `json:"head,omitempty" jsonschema:"filter by source branch (user:branch or org:branch)"`
	Base      string `json:"base,omitempty" jsonschema:"filter by target branch"`
	Page      int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage   int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
	Sort      string `json:"sort,omitempty" jsonschema:"created, updated, popularity, or long-running"`
	Direction string `json:"direction,omitempty" jsonschema:"asc or desc"`
}

// PRViewInput is the input for the pr_view tool.
type PRViewInput struct {
	climcp.ProfileInput
	Repo   string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number int    `json:"number" jsonschema:"pull request number"`
}

// PRDiffInput is the input for the pr_diff tool.
type PRDiffInput struct {
	climcp.ProfileInput
	Repo    string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number  int    `json:"number" jsonschema:"pull request number"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 50)"`
}

// PRCreateInput is the input for the pr_create tool.
type PRCreateInput struct {
	climcp.ProfileInput
	Repo  string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Title string `json:"title" jsonschema:"pull request title"`
	Head  string `json:"head" jsonschema:"source branch"`
	Base  string `json:"base" jsonschema:"target branch"`
	Body  string `json:"body,omitempty" jsonschema:"pull request body"`
	Draft bool   `json:"draft,omitempty" jsonschema:"create as a draft PR"`
}

// PRUpdateInput is the input for the pr_update tool.
type PRUpdateInput struct {
	climcp.ProfileInput
	Repo   string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number int    `json:"number" jsonschema:"pull request number"`
	Title  string `json:"title,omitempty" jsonschema:"new title"`
	Body   string `json:"body,omitempty" jsonschema:"new body"`
	Base   string `json:"base,omitempty" jsonschema:"new target branch"`
}

// PRStateInput is the input for the pr_close and pr_reopen tools.
type PRStateInput struct {
	climcp.ProfileInput
	Repo   string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number int    `json:"number" jsonschema:"pull request number"`
}

// PRMergeInput is the input for the pr_merge tool.
type PRMergeInput struct {
	climcp.ProfileInput
	Repo          string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number        int    `json:"number" jsonschema:"pull request number"`
	MergeMethod   string `json:"merge_method,omitempty" jsonschema:"merge, squash, or rebase (default: merge)"`
	CommitTitle   string `json:"commit_title,omitempty" jsonschema:"merge commit title"`
	CommitMessage string `json:"commit_message,omitempty" jsonschema:"text appended to the merge commit message"`
	SHA           string `json:"sha,omitempty" jsonschema:"require the PR head to match this commit SHA, failing otherwise"`
}

// PRCommentListInput is the input for the pr_comment_list tool.
type PRCommentListInput struct {
	climcp.ProfileInput
	Repo    string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number  int    `json:"number" jsonschema:"pull request number"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page (default: 50)"`
}

// PRCommentCreateInput is the input for the pr_comment_create tool.
type PRCommentCreateInput struct {
	climcp.ProfileInput
	Repo   string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number int    `json:"number" jsonschema:"pull request number"`
	Body   string `json:"body" jsonschema:"comment body"`
}

// PRCommentUpdateInput is the input for the pr_comment_update tool.
type PRCommentUpdateInput struct {
	climcp.ProfileInput
	Repo      string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number    int    `json:"number" jsonschema:"pull request number (contextual only — the comment is looked up by comment_id)"`
	CommentID int64  `json:"comment_id" jsonschema:"comment ID to update"`
	Body      string `json:"body" jsonschema:"new comment body"`
}

// PRReviewListInput is the input for the pr_review_list tool.
type PRReviewListInput struct {
	climcp.ProfileInput
	Repo    string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number  int    `json:"number" jsonschema:"pull request number"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page (default: 50)"`
}

// PRReviewComment is one inline diff comment for the pr_review_create tool.
type PRReviewComment struct {
	Path string `json:"path" jsonschema:"file path the comment attaches to"`
	Line int    `json:"line" jsonschema:"line number within the diff"`
	Body string `json:"body" jsonschema:"comment body"`
}

// PRReviewCreateInput is the input for the pr_review_create tool.
type PRReviewCreateInput struct {
	climcp.ProfileInput
	Repo     string            `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number   int               `json:"number" jsonschema:"pull request number"`
	Event    string            `json:"event" jsonschema:"APPROVE, REQUEST_CHANGES, or COMMENT"`
	Body     string            `json:"body,omitempty" jsonschema:"overall review comment"`
	Comments []PRReviewComment `json:"comments,omitempty" jsonschema:"inline diff comments"`
}

func registerPR(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_list",
		Description: "List GitHub pull requests for a repository",
	}, bin, func(in PRListInput) []string {
		args := []string{"pr", "list"}
		args = appendStr(args, "--repo", in.Repo)
		args = appendStr(args, "--state", in.State)
		args = appendStr(args, "--head", in.Head)
		args = appendStr(args, "--base", in.Base)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		args = appendStr(args, "--sort", in.Sort)
		args = appendStr(args, "--direction", in.Direction)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_view",
		Description: "Show a GitHub pull request's details",
	}, bin, func(in PRViewInput) []string {
		args := []string{"pr", "view", strconv.Itoa(in.Number)}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_diff",
		Description: "Show a GitHub pull request's changed files and per-file unified diff — use for AI code review, together with file_get for full file context",
	}, bin, func(in PRDiffInput) []string {
		args := []string{"pr", "diff", strconv.Itoa(in.Number)}
		args = appendStr(args, "--repo", in.Repo)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_create",
		Description: "Create a new GitHub pull request",
	}, bin, func(in PRCreateInput) []string {
		args := []string{"pr", "create",
			"--title", in.Title,
			"--head", in.Head,
			"--base", in.Base,
		}
		args = appendStr(args, "--repo", in.Repo)
		args = appendStr(args, "--body", in.Body)
		args = appendBool(args, "--draft", in.Draft)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_update",
		Description: "Update an existing GitHub pull request",
	}, bin, func(in PRUpdateInput) []string {
		args := []string{"pr", "update", strconv.Itoa(in.Number)}
		args = appendStr(args, "--repo", in.Repo)
		args = appendStr(args, "--title", in.Title)
		args = appendStr(args, "--body", in.Body)
		args = appendStr(args, "--base", in.Base)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_close",
		Description: "Close a GitHub pull request without merging (reversible via pr_reopen)",
	}, bin, func(in PRStateInput) []string {
		args := []string{"pr", "close", strconv.Itoa(in.Number)}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_reopen",
		Description: "Reopen a closed GitHub pull request",
	}, bin, func(in PRStateInput) []string {
		args := []string{"pr", "reopen", strconv.Itoa(in.Number)}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_merge",
		Description: "Merge a GitHub pull request. IRREVERSIBLE — GitHub has no unmerge API. Only call this when the user has explicitly asked for the merge to happen now",
	}, bin, func(in PRMergeInput) []string {
		args := []string{"pr", "merge", strconv.Itoa(in.Number), "--yes"}
		args = appendStr(args, "--repo", in.Repo)
		args = appendStr(args, "--merge-method", in.MergeMethod)
		args = appendStr(args, "--commit-title", in.CommitTitle)
		args = appendStr(args, "--commit-message", in.CommitMessage)
		args = appendStr(args, "--sha", in.SHA)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_comment_list",
		Description: "List conversation comments on a GitHub pull request",
	}, bin, func(in PRCommentListInput) []string {
		args := []string{"pr", "comment", "list", strconv.Itoa(in.Number)}
		args = appendStr(args, "--repo", in.Repo)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_comment_create",
		Description: "Post a conversation comment on a GitHub pull request",
	}, bin, func(in PRCommentCreateInput) []string {
		args := []string{"pr", "comment", "create", strconv.Itoa(in.Number), "--body", in.Body}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_comment_update",
		Description: "Update an existing conversation comment on a GitHub pull request",
	}, bin, func(in PRCommentUpdateInput) []string {
		args := []string{"pr", "comment", "update", strconv.Itoa(in.Number), strconv.FormatInt(in.CommentID, 10), "--body", in.Body}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_review_list",
		Description: "List inline diff code review comments on a GitHub pull request",
	}, bin, func(in PRReviewListInput) []string {
		args := []string{"pr", "review", "list", strconv.Itoa(in.Number)}
		args = appendStr(args, "--repo", in.Repo)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_review_create",
		Description: "Submit a code review on a GitHub pull request, optionally with inline diff comments (use pr_diff first to find valid path/line pairs)",
	}, bin, func(in PRReviewCreateInput) []string {
		args := []string{"pr", "review", "create", strconv.Itoa(in.Number), "--event", in.Event}
		args = appendStr(args, "--repo", in.Repo)
		args = appendStr(args, "--body", in.Body)
		for _, c := range in.Comments {
			args = append(args, "--comment", fmt.Sprintf("%s:%d:%s", c.Path, c.Line, strings.ReplaceAll(c.Body, "\n", " ")))
		}
		return args
	})
}
