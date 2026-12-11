// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"strconv"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Irreversible tools call github-cli like any other tool. github-cli keeps
// them closed unless a person allowed the command in
// ~/.config/hive-cli/allow.yaml (go-platform-cli pkg/guard); a closed command
// comes back as github-cli's refusal message. This server never reads or
// bypasses the allow file (see CLAUDE.md).

// RepoDeleteInput is the input for the repo_delete tool.
type RepoDeleteInput struct {
	climcp.ProfileInput
	Repo string `json:"repo" jsonschema:"repository to delete (owner/repo)"`
}

// LabelDeleteInput is the input for the label_delete tool.
type LabelDeleteInput struct {
	climcp.ProfileInput
	Repo string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Name string `json:"name" jsonschema:"label name to delete"`
}

// VariableDeleteInput is the input for the variable_delete tool.
type VariableDeleteInput struct {
	climcp.ProfileInput
	Repo string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Name string `json:"name" jsonschema:"Actions variable name to delete"`
}

// IssueCommentDeleteInput is the input for the issue_comment_delete tool.
type IssueCommentDeleteInput struct {
	climcp.ProfileInput
	Repo      string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number    int    `json:"number" jsonschema:"issue number (contextual only — the comment is looked up by comment_id)"`
	CommentID int64  `json:"comment_id" jsonschema:"comment ID to delete"`
}

// PRCommentDeleteInput is the input for the pr_comment_delete tool.
type PRCommentDeleteInput struct {
	climcp.ProfileInput
	Repo      string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number    int    `json:"number" jsonschema:"pull request number (contextual only — the comment is looked up by comment_id)"`
	CommentID int64  `json:"comment_id" jsonschema:"conversation comment ID to delete"`
}

// PRReviewDeleteInput is the input for the pr_review_delete tool.
type PRReviewDeleteInput struct {
	climcp.ProfileInput
	Repo      string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Number    int    `json:"number" jsonschema:"pull request number"`
	CommentID int64  `json:"comment_id" jsonschema:"inline review comment ID to delete (from pr_review_list)"`
}

// PRDeleteInput is the input for the pr_delete tool (always refused).
type PRDeleteInput struct {
	Repo   string `json:"repo,omitempty" jsonschema:"repository (owner/repo)"`
	Number int    `json:"number" jsonschema:"pull request number"`
}

const closedNote = " — closed by default: runs only if a person allowed it in ~/.config/hive-cli/allow.yaml (never edit that file yourself; relay the refusal to the user)"

func registerDelete(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_delete",
		Description: "Delete a GitHub repository with all issues, PRs, Actions and Releases (irreversible)" + closedNote,
	}, bin, func(in RepoDeleteInput) []string {
		return []string{"repo", "delete", in.Repo}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "label_delete",
		Description: "Delete a label; its links on every issue/PR are lost (irreversible)" + closedNote,
	}, bin, func(in LabelDeleteInput) []string {
		return appendStr([]string{"label", "delete", in.Name}, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "variable_delete",
		Description: "Delete a GitHub Actions repository variable; the result returns the old value so variable_set can restore it" + closedNote,
	}, bin, func(in VariableDeleteInput) []string {
		return appendStr([]string{"variable", "delete", in.Name}, "--repo", in.Repo)
	})

	// 위치 인자는 `--` 뒤로 보내 "-"로 시작하는 값이 플래그로 읽히지 않게 한다.
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_comment_delete",
		Description: "Delete a comment on a GitHub issue or pull request conversation (irreversible)" + closedNote,
	}, bin, func(in IssueCommentDeleteInput) []string {
		args := appendStr([]string{"issue", "comment", "delete"}, "--repo", in.Repo)
		return append(args, "--", strconv.Itoa(in.Number), strconv.FormatInt(in.CommentID, 10))
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_comment_delete",
		Description: "Delete a conversation comment on a GitHub pull request (irreversible)" + closedNote,
	}, bin, func(in PRCommentDeleteInput) []string {
		args := appendStr([]string{"pr", "comment", "delete"}, "--repo", in.Repo)
		return append(args, "--", strconv.Itoa(in.Number), strconv.FormatInt(in.CommentID, 10))
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pr_review_delete",
		Description: "Delete an inline code-review comment on a GitHub pull request (irreversible)" + closedNote,
	}, bin, func(in PRReviewDeleteInput) []string {
		args := appendStr([]string{"pr", "review", "delete"}, "--repo", in.Repo)
		return append(args, "--", strconv.Itoa(in.Number), strconv.FormatInt(in.CommentID, 10))
	})

	climcp.RegisterRefusedTool[PRDeleteInput](s, &mcp.Tool{
		Name:        "pr_delete",
		Description: "Delete a GitHub pull request (always refused — the GitHub API has no PR delete; use pr_close)",
	}, "pr delete는 지원하지 않습니다: GitHub API에는 PR을 삭제하는 호출이 없습니다. pr_close로 닫으세요")
}
