// @author Seok Kyun. Choi.
// @since 2026-10-14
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
		Annotations: readOnly,
		Description: "List the configured dooray-cli profiles (name, host, which is the default; no tokens). A profile is one token (one person). Every other tool takes an optional `profile` input; omit it for the default profile. Write tools (messages, comments, tasks) go out under the token owner's name, so check with member_me when unsure.",
	}, bin, func(in ProfileListInput) []string {
		return []string{"config", "profile", "list"}
	})
}
