// @author Seok Kyun. Choi.
// @since 2026-10-24
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// VariableListInput is the input for the variable_list tool.
type VariableListInput struct {
	climcp.ProfileInput
	Repo string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
}

// VariableGetInput is the input for the variable_get tool.
type VariableGetInput struct {
	climcp.ProfileInput
	Repo string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Name string `json:"name" jsonschema:"Actions variable name"`
}

// VariableSetInput is the input for the variable_set tool.
type VariableSetInput struct {
	climcp.ProfileInput
	Repo  string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Name  string `json:"name" jsonschema:"Actions variable name"`
	Value string `json:"value" jsonschema:"variable value (empty string allowed)"`
}

func registerVariable(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "variable_list",
		Description: "List a repository's GitHub Actions variables (name, value, updated time)",
	}, bin, func(in VariableListInput) []string {
		args := []string{"variable", "list"}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "variable_get",
		Description: "Show one GitHub Actions repository variable",
	}, bin, func(in VariableGetInput) []string {
		args := []string{"variable", "get", in.Name}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "variable_set",
		Description: "Set a GitHub Actions repository variable (creates it, or updates it if it exists)",
	}, bin, func(in VariableSetInput) []string {
		args := []string{"variable", "set", in.Name, "--value", in.Value}
		return appendStr(args, "--repo", in.Repo)
	})
}
