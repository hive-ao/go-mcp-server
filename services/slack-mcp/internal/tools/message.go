// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// MessageListInput is the input for the message_list tool.
type MessageListInput struct {
	climcp.ProfileInput
	Channel string `json:"channel" jsonschema:"channel ID"`
	Limit   int    `json:"limit,omitempty" jsonschema:"max messages to return (default 20)"`
}

// MessageSendInput is the input for the message_send tool.
type MessageSendInput struct {
	climcp.ProfileInput
	Channel string `json:"channel" jsonschema:"channel ID"`
	Text    string `json:"text" jsonschema:"message text"`
	Code    bool   `json:"code,omitempty" jsonschema:"send as a fenced code block"`
}

// MessageReplyInput is the input for the message_reply tool.
type MessageReplyInput struct {
	climcp.ProfileInput
	Channel  string `json:"channel" jsonschema:"channel ID"`
	ThreadTS string `json:"thread_ts" jsonschema:"timestamp of the thread's parent message"`
	Text     string `json:"text" jsonschema:"reply text"`
	Code     bool   `json:"code,omitempty" jsonschema:"send as a fenced code block"`
}

// MessageUpdateInput is the input for the message_update tool.
type MessageUpdateInput struct {
	climcp.ProfileInput
	Channel   string `json:"channel" jsonschema:"channel ID"`
	Timestamp string `json:"timestamp" jsonschema:"timestamp of the message to update"`
	Text      string `json:"text" jsonschema:"new message text"`
}

func registerMessage(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "message_list",
		Description: "List a Slack channel's most recent messages, newest first",
	}, bin, func(in MessageListInput) []string {
		args := []string{"message", "list", in.Channel}
		return appendInt(args, "--limit", in.Limit)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "message_send",
		Description: "Send a message to a Slack channel — this cannot be undone once sent " +
			"(message_update can edit it afterward, but not un-send it)",
	}, bin, func(in MessageSendInput) []string {
		args := []string{"message", "send", in.Channel, "--text", in.Text}
		return appendBool(args, "--code", in.Code)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "message_reply",
		Description: "Send a threaded reply to a Slack message — this cannot be undone once sent",
	}, bin, func(in MessageReplyInput) []string {
		args := []string{"message", "reply", in.Channel, in.ThreadTS, "--text", in.Text}
		return appendBool(args, "--code", in.Code)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "message_update",
		Description: "Replace the text of an existing Slack message",
	}, bin, func(in MessageUpdateInput) []string {
		return []string{"message", "update", in.Channel, in.Timestamp, "--text", in.Text}
	})
}
