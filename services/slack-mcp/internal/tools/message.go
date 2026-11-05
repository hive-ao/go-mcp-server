// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"strconv"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// MessageListInput is the input for the message_list tool.
type MessageListInput struct {
	climcp.ProfileInput
	Channel     string `json:"channel" jsonschema:"channel ID or name (e.g. C0123ABCD or #general)"`
	Limit       int    `json:"limit,omitempty" jsonschema:"max messages to return after filtering (default 20)"`
	Oldest      string `json:"oldest,omitempty" jsonschema:"only messages after this time: Slack ts, relative like 2h or 3d, or RFC3339"`
	Latest      string `json:"latest,omitempty" jsonschema:"only messages before this time: Slack ts, relative like 2h or 3d, or RFC3339"`
	Query       string `json:"query,omitempty" jsonschema:"only messages whose text contains this string (case-insensitive)"`
	ThreadsOnly bool   `json:"threads_only,omitempty" jsonschema:"only messages that have replies (thread parents)"`
	MaxChars    *int   `json:"max_chars,omitempty" jsonschema:"truncate each message text to this many characters (default 500, 0 = no truncation)"`
}

// MessageSendInput is the input for the message_send tool.
type MessageSendInput struct {
	climcp.ProfileInput
	Channel string `json:"channel" jsonschema:"channel ID or name (e.g. C0123ABCD or #general)"`
	Text    string `json:"text" jsonschema:"message text"`
	Code    bool   `json:"code,omitempty" jsonschema:"send as a fenced code block"`
}

// MessageReplyInput is the input for the message_reply tool.
type MessageReplyInput struct {
	climcp.ProfileInput
	Channel  string `json:"channel" jsonschema:"channel ID or name (e.g. C0123ABCD or #general)"`
	ThreadTS string `json:"thread_ts" jsonschema:"timestamp of the thread's parent message"`
	Text     string `json:"text" jsonschema:"reply text"`
	Code     bool   `json:"code,omitempty" jsonschema:"send as a fenced code block"`
}

// MessageUpdateInput is the input for the message_update tool.
type MessageUpdateInput struct {
	climcp.ProfileInput
	Channel   string `json:"channel" jsonschema:"channel ID or name (e.g. C0123ABCD or #general)"`
	Timestamp string `json:"timestamp" jsonschema:"timestamp of the message to update"`
	Text      string `json:"text" jsonschema:"new message text"`
}

func registerMessage(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "message_list",
		Description: "List a Slack channel's most recent messages, newest first. Each message carries " +
			"reply_count/latest_reply when it is a thread parent. To find a thread: message_list " +
			"(threads_only, query, oldest) -> thread_view (limit) -> message_reply. Keep limit small " +
			"and use oldest/query to narrow instead of reading everything; long texts are truncated " +
			"to max_chars (default 500, truncated=true on cut messages)",
	}, bin, func(in MessageListInput) []string {
		args := []string{"message", "list", in.Channel}
		args = appendInt(args, "--limit", in.Limit)
		args = appendString(args, "--oldest", in.Oldest)
		args = appendString(args, "--latest", in.Latest)
		args = appendString(args, "--query", in.Query)
		args = appendBool(args, "--threads-only", in.ThreadsOnly)
		return append(args, "--max-chars", strconv.Itoa(maxCharsOrDefault(in.MaxChars)))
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
