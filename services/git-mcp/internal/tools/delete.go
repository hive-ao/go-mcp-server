// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Irreversible git operations call git-cli like any other tool. git-cli keeps
// them closed on every branch unless a person allowed them in
// ~/.config/hive-cli/allow.yaml (go-platform-cli pkg/guard: "reset --hard",
// "clean --force", "push --force", "push --delete"), and still refuses
// protected branches on top of that. A closed command comes back as
// git-cli's not_allowed error. This server never reads or bypasses the file.

const closedNote = " — closed by default: runs only if a person allowed it in ~/.config/hive-cli/allow.yaml (never edit that file yourself; relay the refusal to the user)"

// RepoResetHardInput is the input for the repo_reset_hard tool.
type RepoResetHardInput struct {
	BaseDir string `json:"base_dir" jsonschema:"path to run in: one repository, a directory of repositories, or a glob"`
	Ref     string `json:"ref,omitempty" jsonschema:"commit/branch to reset to (default HEAD)"`
}

// RepoCleanForceInput is the input for the repo_clean_force tool.
type RepoCleanForceInput struct {
	BaseDir     string `json:"base_dir" jsonschema:"path to run in: one repository, a directory of repositories, or a glob"`
	Directories bool   `json:"directories,omitempty" jsonschema:"also remove untracked directories (-d)"`
}

// RepoPushForceInput is the input for the repo_push_force tool.
type RepoPushForceInput struct {
	BaseDir string `json:"base_dir" jsonschema:"path to run in: one repository, a directory of repositories, or a glob"`
	Remote  string `json:"remote,omitempty" jsonschema:"remote name (default: git's upstream)"`
	Branch  string `json:"branch,omitempty" jsonschema:"branch to force-push (needs remote)"`
	Lease   bool   `json:"lease,omitempty" jsonschema:"use --force-with-lease instead of --force"`
}

// RepoPushDeleteInput is the input for the repo_push_delete tool.
type RepoPushDeleteInput struct {
	BaseDir string `json:"base_dir" jsonschema:"path to run in: one repository, a directory of repositories, or a glob"`
	Remote  string `json:"remote" jsonschema:"remote name"`
	Branch  string `json:"branch" jsonschema:"remote branch or tag to delete"`
}

func registerDelete(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_reset_hard",
		Description: "git reset --hard in each repository, discarding uncommitted changes (irreversible)" + closedNote,
	}, bin, func(in RepoResetHardInput) []string {
		args := baseDirArgs(in.BaseDir, "reset", "--hard")
		if in.Ref != "" {
			args = append(args, in.Ref)
		}
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_clean_force",
		Description: "git clean -f in each repository, removing untracked files (irreversible)" + closedNote,
	}, bin, func(in RepoCleanForceInput) []string {
		if in.Directories {
			return baseDirArgs(in.BaseDir, "clean", "-fd")
		}
		return baseDirArgs(in.BaseDir, "clean", "-f")
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_push_force",
		Description: "Force-push, overwriting remote history (irreversible; protected branches are always refused)" + closedNote,
	}, bin, func(in RepoPushForceInput) []string {
		flag := "--force"
		if in.Lease {
			flag = "--force-with-lease"
		}
		args := baseDirArgs(in.BaseDir, "push", flag)
		if in.Remote != "" {
			args = append(args, in.Remote)
			if in.Branch != "" {
				args = append(args, in.Branch)
			}
		}
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_push_delete",
		Description: "Delete a remote branch or tag (irreversible; protected branches are always refused)" + closedNote,
	}, bin, func(in RepoPushDeleteInput) []string {
		return baseDirArgs(in.BaseDir, "push", in.Remote, "--delete", in.Branch)
	})
}
