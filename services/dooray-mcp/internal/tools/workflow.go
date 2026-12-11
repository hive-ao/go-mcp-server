// @author Seok Kyun. Choi.
// @since 2026-07-16
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// WorkflowListInput is the input for the workflow_list tool.
type WorkflowListInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"Dooray project code"`
}

func registerWorkflow(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "workflow_list",
		Annotations: readOnly,
		Description: "List a Dooray project's workflows (statuses) — use this to discover the workflow_id that post_workflow requires",
	}, bin, func(in WorkflowListInput) []string {
		return []string{"workflow", "list", "--project", in.Project}
	})
}
