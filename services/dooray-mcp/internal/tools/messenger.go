// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// MessengerSendInput is the input for the messenger_send tool.
type MessengerSendInput struct {
	climcp.ProfileInput
	Channel string `json:"channel" jsonschema:"target messenger channel ID"`
	Text    string `json:"text" jsonschema:"message text"`
}

// MessengerDMInput is the input for the messenger_dm tool.
type MessengerDMInput struct {
	climcp.ProfileInput
	To   string `json:"to" jsonschema:"recipient's organizationMemberId"`
	Text string `json:"text" jsonschema:"message text"`
}

// MessengerChannelMembersInput is the input for the messenger_channel_members tool.
type MessengerChannelMembersInput struct {
	climcp.ProfileInput
	ChannelID string `json:"channel_id" jsonschema:"messenger channel ID"`
}

// MessengerChannelListInput is the input for the messenger_channel_list tool.
type MessengerChannelListInput struct {
	climcp.ProfileInput
	WithNames bool `json:"with_names,omitempty" jsonschema:"attach the counterpart's name to direct channels (one extra lookup per channel)"`
}

func registerMessenger(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "messenger_send",
		Description: "Send a message to a Dooray messenger channel. Goes out under the name of the token's owner for the selected profile; if unsure whose name it is, check with member_me (pass the same profile).",
	}, bin, func(in MessengerSendInput) []string {
		return []string{"messenger", "send", "--channel", in.Channel, "--text", in.Text}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "messenger_dm",
		Description: "Send a 1:1 direct message via Dooray messenger. `to` is an organizationMemberId, not a name: if only the name is known, call member_search first to get the id (confirm with the user when several members match). Goes out under the name of the token's owner for the selected profile; if unsure whose name it is, check with member_me (pass the same profile).",
	}, bin, func(in MessengerDMInput) []string {
		return []string{"messenger", "dm", "--to", in.To, "--text", in.Text}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "messenger_channel_list",
		Description: "List the caller's Dooray messenger channels. Direct channels carry only participant ids; set with_names=true to get the counterpart's name",
	}, bin, func(in MessengerChannelListInput) []string {
		args := []string{"messenger", "channel", "list"}
		if in.WithNames {
			args = append(args, "--with-names")
		}
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "messenger_channel_members",
		Description: "List participants of a Dooray messenger channel with their organizationMemberId, name and email",
	}, bin, func(in MessengerChannelMembersInput) []string {
		return []string{"messenger", "channel", "members", in.ChannelID}
	})
}
