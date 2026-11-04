// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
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
}
