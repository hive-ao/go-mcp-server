// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// WorkflowListInput is the input for the workflow_list tool.
type WorkflowListInput struct {
	climcp.ProfileInput
	Repo    string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

// WorkflowToggleInput is the input for the workflow_enable and workflow_disable tools.
type WorkflowToggleInput struct {
	climcp.ProfileInput
	Repo     string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Workflow string `json:"workflow" jsonschema:"workflow file name (deploy.yml) or numeric workflow ID"`
}

// WorkflowRunInput is the input for the workflow_run tool.
type WorkflowRunInput struct {
	climcp.ProfileInput
	Repo     string   `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Workflow string   `json:"workflow" jsonschema:"workflow file name (deploy.yml) or numeric workflow ID; it must have on.workflow_dispatch"`
	Ref      string   `json:"ref" jsonschema:"branch or tag to run on"`
	Inputs   []string `json:"inputs,omitempty" jsonschema:"workflow_dispatch inputs, each as KEY=VALUE"`
}

func registerWorkflow(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "workflow_list",
		Description: "List a repository's GitHub Actions workflow definitions",
	}, bin, func(in WorkflowListInput) []string {
		args := []string{"workflow", "list"}
		args = appendStr(args, "--repo", in.Repo)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "workflow_enable",
		Description: "Enable a GitHub Actions workflow",
	}, bin, func(in WorkflowToggleInput) []string {
		args := []string{"workflow", "enable", in.Workflow}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "workflow_disable",
		Description: "Disable a GitHub Actions workflow (re-enable with workflow_enable)",
	}, bin, func(in WorkflowToggleInput) []string {
		args := []string{"workflow", "disable", in.Workflow}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "workflow_run",
		Description: "Manually run a GitHub Actions workflow on a branch or tag (workflow_dispatch); the new run ID is not returned, find it with run_list",
	}, bin, func(in WorkflowRunInput) []string {
		args := []string{"workflow", "run", in.Workflow, "--ref", in.Ref, "--yes"}
		args = appendStr(args, "--repo", in.Repo)
		return appendStrSlice(args, "--input", in.Inputs)
	})
}
