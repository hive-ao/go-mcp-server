// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ProjectListInput is the input for the project_list tool.
type ProjectListInput struct {
	climcp.ProfileInput
	Type  string `json:"type,omitempty" jsonschema:"private or public"`
	Scope string `json:"scope,omitempty" jsonschema:"private or public"`
	State string `json:"state,omitempty" jsonschema:"active or archived"`
	Page  int    `json:"page,omitempty" jsonschema:"page number, 0-based (default: 0)"`
	Size  int    `json:"size,omitempty" jsonschema:"page size, max 100 (default: 20)"`
}

// ProjectGetInput is the input for the project_get tool.
type ProjectGetInput struct {
	climcp.ProfileInput
	Code string `json:"code" jsonschema:"project code or ID"`
}

func registerProject(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_list",
		Annotations: readOnly,
		Description: "List Dooray projects accessible to the configured token",
	}, bin, func(in ProjectListInput) []string {
		args := []string{"project", "list"}
		args = appendStr(args, "--type", in.Type)
		args = appendStr(args, "--scope", in.Scope)
		args = appendStr(args, "--state", in.State)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--size", in.Size)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_get",
		Annotations: readOnly,
		Description: "Show a Dooray project's details",
	}, bin, func(in ProjectGetInput) []string {
		return []string{"project", "get", in.Code}
	})
}
