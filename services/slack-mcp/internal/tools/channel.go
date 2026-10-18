// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ChannelListInput is the input for the channel_list tool.
type ChannelListInput struct {
	climcp.ProfileInput
	Types []string `json:"types,omitempty" jsonschema:"channel types to include (default: public_channel, private_channel)"`
}

// ChannelViewInput is the input for the channel_view tool.
type ChannelViewInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"channel ID"`
}

// ChannelMembersInput is the input for the channel_members tool.
type ChannelMembersInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"channel ID"`
}

func registerChannel(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "channel_list",
		Description: "List Slack channels the bot can see",
	}, bin, func(in ChannelListInput) []string {
		args := []string{"channel", "list"}
		if len(in.Types) > 0 {
			args = append(args, "--types", joinComma(in.Types))
		}
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "channel_view",
		Description: "Show a Slack channel's details (topic, purpose, member count)",
	}, bin, func(in ChannelViewInput) []string {
		return []string{"channel", "view", in.ID}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "channel_members",
		Description: "List the user IDs of every member of a Slack channel",
	}, bin, func(in ChannelMembersInput) []string {
		return []string{"channel", "members", in.ID}
	})
}
