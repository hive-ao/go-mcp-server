// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// RepoStatusInput is the input for the repo_status tool.
type RepoStatusInput struct {
	BaseDir string `json:"base_dir" jsonschema:"path (absolute/relative/glob) git-cli searches for git repositories"`
}

// RepoLogInput is the input for the repo_log tool.
type RepoLogInput struct {
	BaseDir string `json:"base_dir" jsonschema:"path (absolute/relative/glob) git-cli searches for git repositories"`
	Limit   int    `json:"limit,omitempty" jsonschema:"number of log entries per repository (default: 20)"`
}

// RepoDiffInput is the input for the repo_diff tool.
type RepoDiffInput struct {
	BaseDir string `json:"base_dir" jsonschema:"path (absolute/relative/glob) git-cli searches for git repositories"`
	Staged  bool   `json:"staged,omitempty" jsonschema:"show staged changes (git diff --staged) instead of unstaged"`
}

// RepoBranchListInput is the input for the repo_branch_list tool.
type RepoBranchListInput struct {
	BaseDir string `json:"base_dir" jsonschema:"path (absolute/relative/glob) git-cli searches for git repositories"`
	All     bool   `json:"all,omitempty" jsonschema:"include remote-tracking branches (git branch -a)"`
}

// RepoRemoteListInput is the input for the repo_remote_list tool.
type RepoRemoteListInput struct {
	BaseDir string `json:"base_dir" jsonschema:"path (absolute/relative/glob) git-cli searches for git repositories"`
}

// RepoFetchInput is the input for the repo_fetch tool.
type RepoFetchInput struct {
	BaseDir string `json:"base_dir" jsonschema:"path (absolute/relative/glob) git-cli searches for git repositories"`
}

// RepoPullInput is the input for the repo_pull tool.
type RepoPullInput struct {
	BaseDir string `json:"base_dir" jsonschema:"path (absolute/relative/glob) git-cli searches for git repositories"`
}

// RepoCheckoutInput is the input for the repo_checkout tool.
type RepoCheckoutInput struct {
	BaseDir string `json:"base_dir" jsonschema:"path (absolute/relative/glob) git-cli searches for git repositories"`
	Branch  string `json:"branch" jsonschema:"name of an existing branch to switch to; does not create a new branch"`
}

func registerRepo(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_status",
		Description: "Show git status across every repository under base_dir. Each repository's outcome is reported separately in the result — check the per-repo success field, since a single call can mix successes and failures",
	}, bin, func(in RepoStatusInput) []string {
		return baseDirArgs(in.BaseDir, "status")
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_log",
		Description: "Show recent commit log (--oneline) across every repository under base_dir",
	}, bin, func(in RepoLogInput) []string {
		limit := in.Limit
		if limit <= 0 {
			limit = 20
		}
		return baseDirArgs(in.BaseDir, "log", "--oneline", "-n", strconv.Itoa(limit))
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_diff",
		Description: "Show uncommitted changes (or staged changes) across every repository under base_dir",
	}, bin, func(in RepoDiffInput) []string {
		args := baseDirArgs(in.BaseDir, "diff")
		return appendBool(args, "--staged", in.Staged)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_branch_list",
		Description: "List local (or all, including remote-tracking) branches across every repository under base_dir",
	}, bin, func(in RepoBranchListInput) []string {
		args := baseDirArgs(in.BaseDir, "branch")
		return appendBool(args, "-a", in.All)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_remote_list",
		Description: "List configured remotes (git remote -v) across every repository under base_dir",
	}, bin, func(in RepoRemoteListInput) []string {
		return baseDirArgs(in.BaseDir, "remote", "-v")
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_fetch",
		Description: "Fetch from the remote (no local changes) across every repository under base_dir",
	}, bin, func(in RepoFetchInput) []string {
		return baseDirArgs(in.BaseDir, "fetch")
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_pull",
		Description: "Pull from the remote across every repository under base_dir",
	}, bin, func(in RepoPullInput) []string {
		return baseDirArgs(in.BaseDir, "pull")
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_checkout",
		Description: "Switch to an existing branch across every repository under base_dir (does not create a new branch)",
	}, bin, func(in RepoCheckoutInput) []string {
		return baseDirArgs(in.BaseDir, "checkout", in.Branch)
	})
}
