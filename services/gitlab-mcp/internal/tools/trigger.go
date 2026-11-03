// @author Seok Kyun. Choi.
// @since 2026-10-26
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// ProjectTriggerCreateInput is the input for the project_trigger_create tool.
type ProjectTriggerCreateInput struct {
	climcp.ProfileInput
	Project     string `json:"project" jsonschema:"GitLab project path (group/project)"`
	Description string `json:"description,omitempty" jsonschema:"trigger description"`
	Out         string `json:"out" jsonschema:"file to write the token to (mode 0600); the call fails if it already exists"`
}

// ProjectVariableSetInput is the input for the project_variable_set tool.
type ProjectVariableSetInput struct {
	climcp.ProfileInput
	Project          string `json:"project" jsonschema:"GitLab project path (group/project)"`
	Key              string `json:"key" jsonschema:"variable key"`
	Value            string `json:"value,omitempty" jsonschema:"variable value; exactly one of value or value_file"`
	ValueFile        string `json:"value_file,omitempty" jsonschema:"path of a file holding the value (one trailing newline is trimmed); '-' (stdin) is not supported; exactly one of value or value_file"`
	Protected        bool   `json:"protected,omitempty" jsonschema:"expose only on protected branches and tags"`
	Masked           bool   `json:"masked,omitempty" jsonschema:"mask the value in job logs"`
	Raw              bool   `json:"raw,omitempty" jsonschema:"disable $ variable expansion in the value"`
	Type             string `json:"type,omitempty" jsonschema:"env_var or file (default: env_var)"`
	EnvironmentScope string `json:"environment_scope,omitempty" jsonschema:"environment scope (default: *)"`
}

func registerTrigger(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_trigger_list",
		Description: "List a GitLab project's pipeline trigger tokens (only the last 4 characters of each token are shown)",
	}, bin, func(in ProjectViewInput) []string {
		return []string{"project", "trigger", "list", in.Project}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_trigger_create",
		Description: "Create a pipeline trigger token. The token is written only to the out file (mode 0600) and never appears in the response; the call fails if the file already exists",
	}, bin, func(in ProjectTriggerCreateInput) []string {
		args := []string{"project", "trigger", "create", in.Project}
		args = appendStr(args, "--description", in.Description)
		return appendStr(args, "--out", in.Out)
	})
}

func registerVariable(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_variable_list",
		Description: "List a GitLab project's CI/CD variables (key, type, protected, masked, raw, scope — values are never shown)",
	}, bin, func(in ProjectViewInput) []string {
		return []string{"project", "variable", "list", in.Project}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_variable_set",
		Description: "Create a CI/CD variable, or update it if the same key and scope exist. Give exactly one of value or value_file; for secrets use value_file so the value stays out of the conversation. value_file '-' (stdin) is not supported. The response never contains the value",
	}, bin, func(in ProjectVariableSetInput) []string {
		args := []string{"project", "variable", "set", in.Project, in.Key}
		args = appendStr(args, "--value", in.Value)
		args = appendStr(args, "--value-file", in.ValueFile)
		args = appendBool(args, "--protected", in.Protected)
		args = appendBool(args, "--masked", in.Masked)
		args = appendBool(args, "--raw", in.Raw)
		args = appendStr(args, "--type", in.Type)
		return appendStr(args, "--environment-scope", in.EnvironmentScope)
	})
}
