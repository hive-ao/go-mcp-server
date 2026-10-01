// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// MessengerSendInput is the input for the messenger_send tool.
type MessengerSendInput struct {
	Channel string `json:"channel" jsonschema:"target messenger channel ID"`
	Text    string `json:"text" jsonschema:"message text"`
}

// MessengerDMInput is the input for the messenger_dm tool.
type MessengerDMInput struct {
	To   string `json:"to" jsonschema:"recipient's organizationMemberId"`
	Text string `json:"text" jsonschema:"message text"`
}

// MessengerChannelMembersInput is the input for the messenger_channel_members tool.
type MessengerChannelMembersInput struct {
	ChannelID string `json:"channel_id" jsonschema:"messenger channel ID"`
}

func registerMessenger(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "messenger_send",
		Description: "Send a message to a Dooray messenger channel",
	}, bin, func(in MessengerSendInput) []string {
		return []string{"messenger", "send", "--channel", in.Channel, "--text", in.Text}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "messenger_dm",
		Description: "Send a 1:1 direct message via Dooray messenger",
	}, bin, func(in MessengerDMInput) []string {
		return []string{"messenger", "dm", "--to", in.To, "--text", in.Text}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "messenger_channel_list",
		Description: "List the caller's Dooray messenger channels",
	}, bin, func(in struct{}) []string {
		return []string{"messenger", "channel", "list"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "messenger_channel_members",
		Description: "List participants of a Dooray messenger channel",
	}, bin, func(in MessengerChannelMembersInput) []string {
		return []string{"messenger", "channel", "members", in.ChannelID}
	})
}
