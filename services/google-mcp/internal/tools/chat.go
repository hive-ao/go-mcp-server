// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// accountNote is added to the descriptions of the Chat and Keep tools: both
// APIs are believed to work only with Workspace (company/school) accounts.
const accountNote = " Believed to work only with a Google Workspace account; on a personal account google-cli answers with error code account_type."

// ChatPageInput holds the paging flags of the Chat list commands.
type ChatPageInput struct {
	climcp.ProfileInput
	Max       int    `json:"max,omitempty" jsonschema:"max items (default 25)"`
	PageToken string `json:"page_token,omitempty" jsonschema:"nextPageToken of the previous result"`
}

// ChatSpaceListInput is the input for chat_space_list.
type ChatSpaceListInput struct {
	ChatPageInput
	Filter string `json:"filter,omitempty" jsonschema:"filter, e.g. spaceType = \"SPACE\""`
}

// ChatSpaceInput addresses one space.
type ChatSpaceInput struct {
	climcp.ProfileInput
	Space string `json:"space" jsonschema:"space name (spaces/ID) or ID"`
}

// ChatSpaceCreateInput is the input for chat_space_create.
type ChatSpaceCreateInput struct {
	climcp.ProfileInput
	Name string `json:"name" jsonschema:"display name of the new space"`
}

// ChatMemberListInput is the input for chat_member_list.
type ChatMemberListInput struct {
	ChatSpaceInput
	Max       int    `json:"max,omitempty" jsonschema:"max items (default 25)"`
	PageToken string `json:"page_token,omitempty" jsonschema:"nextPageToken of the previous result"`
}

// ChatMessageListInput is the input for chat_message_list.
type ChatMessageListInput struct {
	ChatMemberListInput
	Since string `json:"since,omitempty" jsonschema:"only messages after this time (RFC 3339)"`
	Desc  bool   `json:"desc,omitempty" jsonschema:"newest first (default oldest first)"`
}

// ChatMessageInput addresses one message.
type ChatMessageInput struct {
	climcp.ProfileInput
	Message string `json:"message" jsonschema:"message name spaces/ID/messages/ID"`
}

// ChatSendInput is the input for chat_message_send.
type ChatSendInput struct {
	ChatSpaceInput
	Text      string `json:"text,omitempty" jsonschema:"message text"`
	TextFile  string `json:"text_file,omitempty" jsonschema:"local file to read the text from"`
	Thread    string `json:"thread,omitempty" jsonschema:"reply in this thread (spaces/ID/threads/ID)"`
	ThreadKey string `json:"thread_key,omitempty" jsonschema:"thread key (same key, same thread)"`
}

// ChatUpdateInput is the input for chat_message_update.
type ChatUpdateInput struct {
	ChatMessageInput
	Text     string `json:"text,omitempty" jsonschema:"new text"`
	TextFile string `json:"text_file,omitempty" jsonschema:"local file to read the new text from"`
}

func registerChat(s *mcp.Server, bin string) {
	reg(s, bin, "chat_space_list", "List the Google Chat spaces (rooms and DMs) I belong to."+accountNote, func(in ChatSpaceListInput) []string {
		args := appendString([]string{"chat", "space", "list"}, "--filter", in.Filter)
		args = appendInt(args, "--max", in.Max)
		return appendString(args, "--page-token", in.PageToken)
	})
	reg(s, bin, "chat_space_view", "Show one Chat space."+accountNote, func(in ChatSpaceInput) []string { return []string{"chat", "space", "view", in.Space} })
	reg(s, bin, "chat_space_create", "Create a named Chat space."+accountNote, func(in ChatSpaceCreateInput) []string { return []string{"chat", "space", "create", in.Name} })
	reg(s, bin, "chat_member_list", "List the members of a Chat space."+accountNote, func(in ChatMemberListInput) []string {
		args := appendInt([]string{"chat", "member", "list", in.Space}, "--max", in.Max)
		return appendString(args, "--page-token", in.PageToken)
	})
	reg(s, bin, "chat_message_list", "List the messages of a Chat space (oldest first by default)."+accountNote, func(in ChatMessageListInput) []string {
		args := appendInt([]string{"chat", "message", "list", in.Space}, "--max", in.Max)
		args = appendString(args, "--page-token", in.PageToken)
		args = appendString(args, "--since", in.Since)
		return appendBool(args, "--desc", in.Desc)
	})
	reg(s, bin, "chat_message_view", "Show one Chat message."+accountNote, func(in ChatMessageInput) []string { return []string{"chat", "message", "view", in.Message} })
	reg(s, bin, "chat_message_send", "Send a Chat message. It cannot be recalled."+blocked+accountNote, func(in ChatSendInput) []string {
		args := appendString([]string{"chat", "message", "send", in.Space}, "--text", in.Text)
		args = appendString(args, "--text-file", in.TextFile)
		args = appendString(args, "--thread", in.Thread)
		return appendString(args, "--thread-key", in.ThreadKey)
	})
	reg(s, bin, "chat_message_update", "Edit the text of a Chat message I sent."+blocked+accountNote, func(in ChatUpdateInput) []string {
		args := appendString([]string{"chat", "message", "update", in.Message}, "--text", in.Text)
		return appendString(args, "--text-file", in.TextFile)
	})
	reg(s, bin, "chat_message_delete", "Delete a Chat message I sent."+blocked+accountNote, func(in ChatMessageInput) []string {
		return []string{"chat", "message", "delete", in.Message}
	})
}
