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
}
