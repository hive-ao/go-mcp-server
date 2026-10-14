// @author Seok Kyun. Choi.
// @since 2026-10-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ProfileListInput is the input for the profile_list tool.
type ProfileListInput struct{}

func registerProfile(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "profile_list",
		Description: "List the configured gitlab-cli profiles (name, host, which is the default; no tokens). Every other tool takes an optional `profile` input; when several GitLab hosts are configured, pick the profile here, and when the user gives a GitLab URL use the profile whose host matches it.",
	}, bin, func(in ProfileListInput) []string {
		return []string{"config", "profile", "list"}
	})
}
