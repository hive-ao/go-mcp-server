// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ProfileInput is the input for tools that take only a profile.
type ProfileInput struct {
	Profile string `json:"profile,omitempty" jsonschema:"cloudflare-cli profile (account) to use; omit for the default profile"`
}

// PagesDeploymentListInput is the input for the pages_deployment_list tool.
type PagesDeploymentListInput struct {
	Project string `json:"project" jsonschema:"Pages project name"`
	Limit   int    `json:"limit,omitempty" jsonschema:"max deployments to return, newest first (default 10)"`
	Profile string `json:"profile,omitempty" jsonschema:"cloudflare-cli profile (account) to use; omit for the default profile"`
}

func registerWorkers(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "worker_list",
		Description: "List the account's Workers scripts (name, created/modified time)",
	}, bin, func(in ProfileInput) []string {
		return appendStr([]string{"worker", "list"}, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pages_project_list",
		Description: "List the account's Pages projects (domains, production branch, latest deployment status)",
	}, bin, func(in ProfileInput) []string {
		return appendStr([]string{"pages", "list"}, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pages_deployment_list",
		Description: "List a Pages project's recent deployments with their status, newest first",
	}, bin, func(in PagesDeploymentListInput) []string {
		args := []string{"pages", "deployments", in.Project}
		args = appendInt(args, "--limit", in.Limit)
		return appendStr(args, "--profile", in.Profile)
	})
}
