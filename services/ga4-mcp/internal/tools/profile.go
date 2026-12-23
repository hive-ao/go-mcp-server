// @author Seok Kyun. Choi.
// @since 2026-10-18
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
		Description: "List the configured ga4-cli profiles (name, which is the default). A profile is one connection (a Google account login or a service account) and its default property. Every other tool takes an optional `profile` input; omit it for the default profile.",
	}, bin, func(in ProfileListInput) []string {
		return []string{"config", "profile", "list"}
	})
}
