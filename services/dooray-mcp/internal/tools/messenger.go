// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"strconv"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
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

// MessengerMessageListInput is the input for the messenger_message_list tool.
type MessengerMessageListInput struct {
	climcp.ProfileInput
	ChannelID string `json:"channel_id" jsonschema:"messenger channel ID (or a message's threadChannelId to read its thread)"`
	Size      int    `json:"size,omitempty" jsonschema:"max messages to read (server cap 1000); omit for the CLI default"`
	Before    string `json:"before,omitempty" jsonschema:"read messages older than this message ID, newest first"`
	After     string `json:"after,omitempty" jsonschema:"read messages newer than this message ID, oldest first"`
	Since     string `json:"since,omitempty" jsonschema:"read messages at or after this RFC 3339 time, oldest first (scans backwards, up to size)"`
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
		Annotations: readOnly,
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
		Annotations: readOnly,
		Description: "List participants of a Dooray messenger channel with their organizationMemberId, name and email",
	}, bin, func(in MessengerChannelMembersInput) []string {
		return []string{"messenger", "channel", "members", in.ChannelID}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "messenger_message_list",
		Description: "Read messages of a Dooray messenger channel (or of a thread: pass a message's threadChannelId as channel_id). Default is newest first; before/after take a message ID, since takes an RFC 3339 time (oldest first). The result says when it was cut off at size. Get the channel_id from messenger_channel_list. Read-only.",
		Annotations: readOnly,
	}, bin, func(in MessengerMessageListInput) []string {
		args := []string{"messenger", "message", "list", in.ChannelID}
		if in.Size > 0 {
			args = append(args, "--size", strconv.Itoa(in.Size))
		}
		if in.Before != "" {
			args = append(args, "--before", in.Before)
		}
		if in.After != "" {
			args = append(args, "--after", in.After)
		}
		if in.Since != "" {
			args = append(args, "--since", in.Since)
		}
		return args
	})
}
