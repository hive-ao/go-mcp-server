// @author Seok Kyun. Choi.
// @since 2026-07-26
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// CommitListInput is the input for the commit_list tool.
type CommitListInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Ref     string `json:"ref,omitempty" jsonschema:"branch, tag, or SHA (default: the project's default branch)"`
	Path    string `json:"path,omitempty" jsonschema:"only commits touching this file path"`
	Author  string `json:"author,omitempty" jsonschema:"filter by author"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

// CommitViewInput is the input for the commit_view/commit_comment_list/
// commit_status_list tools.
type CommitViewInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	SHA     string `json:"sha" jsonschema:"commit SHA"`
}

// CommitCompareInput is the input for the commit_compare tool.
type CommitCompareInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	From    string `json:"from" jsonschema:"base ref (branch, tag, or SHA)"`
	To      string `json:"to" jsonschema:"target ref (branch, tag, or SHA)"`
}

// CommitCommentCreateInput is the input for the commit_comment_create tool.
type CommitCommentCreateInput struct {
	climcp.ProfileInput
	Project  string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	SHA      string `json:"sha" jsonschema:"commit SHA"`
	Body     string `json:"body" jsonschema:"comment body"`
	Path     string `json:"path,omitempty" jsonschema:"file path for an inline comment; omit for a general comment"`
	Line     int    `json:"line,omitempty" jsonschema:"line number for an inline comment (requires path)"`
	LineType string `json:"line_type,omitempty" jsonschema:"'new' or 'old' (default: new)"`
}

// CommitStatusSetInput is the input for the commit_status_set tool.
type CommitStatusSetInput struct {
	climcp.ProfileInput
	Project     string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	SHA         string `json:"sha" jsonschema:"commit SHA"`
	State       string `json:"state" jsonschema:"pending, running, success, failed, or canceled"`
	Ref         string `json:"ref,omitempty" jsonschema:"branch/tag, needed when the SHA is ambiguous"`
	Name        string `json:"name,omitempty" jsonschema:"status name (default: default)"`
	Context     string `json:"context,omitempty" jsonschema:"alias for name"`
	TargetURL   string `json:"target_url,omitempty" jsonschema:"link to build/check details"`
	Description string `json:"description,omitempty" jsonschema:"status description"`
}

func registerCommit(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "commit_list",
		Description: "List GitLab commits for a project",
	}, bin, func(in CommitListInput) []string {
		args := []string{"commit", "list"}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--ref", in.Ref)
		args = appendStr(args, "--path", in.Path)
		args = appendStr(args, "--author", in.Author)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "commit_view",
		Description: "Show a GitLab commit's details",
	}, bin, func(in CommitViewInput) []string {
		args := []string{"commit", "view", in.SHA}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "commit_compare",
		Description: "Compare two refs (branches, tags, or commit SHAs) — returns commits and diffs between them",
	}, bin, func(in CommitCompareInput) []string {
		args := []string{"commit", "compare", in.From, in.To}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "commit_comment_list",
		Description: "List the comments posted on a GitLab commit",
	}, bin, func(in CommitViewInput) []string {
		args := []string{"commit", "comment", "list", in.SHA}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "commit_comment_create",
		Description: "Post a comment on a GitLab commit, optionally anchored to a specific file/line",
	}, bin, func(in CommitCommentCreateInput) []string {
		args := []string{"commit", "comment", "create", in.SHA, in.Body}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--path", in.Path)
		args = appendInt(args, "--line", in.Line)
		args = appendStr(args, "--line-type", in.LineType)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "commit_status_list",
		Description: "List the CI/external statuses reported for a GitLab commit",
	}, bin, func(in CommitViewInput) []string {
		args := []string{"commit", "status", "list", in.SHA}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "commit_status_set",
		Description: "Report a status against a GitLab commit (for external CI/bot integration; overwrites an existing status with the same name)",
	}, bin, func(in CommitStatusSetInput) []string {
		args := []string{"commit", "status", "set", in.SHA, "--state", in.State}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--ref", in.Ref)
		args = appendStr(args, "--name", in.Name)
		args = appendStr(args, "--context", in.Context)
		args = appendStr(args, "--target-url", in.TargetURL)
		args = appendStr(args, "--description", in.Description)
		return args
	})
}
