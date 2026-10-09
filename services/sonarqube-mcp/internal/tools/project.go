// @author Seok Kyun. Choi.
// @since 2026-10-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ProjectListInput is the input for the project_list tool.
type ProjectListInput struct {
	Profile string `json:"profile,omitempty" jsonschema:"sonar-cli profile name (a SonarQube Server or Cloud instance); omit for the default profile"`
	Query   string `json:"query,omitempty" jsonschema:"substring of the project name or key"`
	Limit   int    `json:"limit,omitempty" jsonschema:"max projects (default 50, max 500)"`
}

func registerProject(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_list",
		Description: "List SonarQube projects (key and name) the token can see. Use this to find the project key the other tools need. Cloud profiles are scoped to their organization.",
	}, bin, func(in ProjectListInput) []string {
		args := []string{"project", "list"}
		args = appendStr(args, "--profile", in.Profile)
		args = appendStr(args, "--query", in.Query)
		args = appendInt(args, "--limit", in.Limit)
		return args
	})
}
