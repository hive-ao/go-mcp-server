// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"strconv"
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func joinComma(v []string) string { return strings.Join(v, ",") }

// BotChatInfoInput is the input for the bot_chat_info tool.
type BotChatInfoInput struct {
	climcp.ProfileInput
	Chat string `json:"chat" jsonschema:"chat id (negative for groups, -100… for channels/supergroups) or @channelusername"`
	Full bool   `json:"full,omitempty" jsonschema:"return the whole getChat result instead of the summary"`
}

// BotChatMembersCountInput is the input for the bot_chat_members_count tool.
type BotChatMembersCountInput struct {
	climcp.ProfileInput
	Chat string `json:"chat" jsonschema:"chat id (negative for groups, -100… for channels/supergroups) or @channelusername"`
}

// BotChatAdminsInput is the input for the bot_chat_admins tool.
type BotChatAdminsInput struct {
	climcp.ProfileInput
	Chat string `json:"chat" jsonschema:"chat id (negative for groups, -100… for channels/supergroups) or @channelusername"`
}

// BotChatMemberInput is the input for the bot_chat_member tool.
type BotChatMemberInput struct {
	climcp.ProfileInput
	Chat   string `json:"chat" jsonschema:"chat id (negative for groups, -100… for channels/supergroups) or @channelusername"`
	UserID int64  `json:"user_id" jsonschema:"numeric Telegram user id"`
}

// BotFileInfoInput is the input for the bot_file_info tool.
type BotFileInfoInput struct {
	climcp.ProfileInput
	FileID string `json:"file_id" jsonschema:"file_id from a message or update"`
}

// BotFileDownloadInput is the input for the bot_file_download tool.
type BotFileDownloadInput struct {
	climcp.ProfileInput
	FileID string `json:"file_id" jsonschema:"file_id from a message or update"`
	Out    string `json:"out,omitempty" jsonschema:"local path to save to (refused if it already exists)"`
}

func registerBotChat(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_chat_info",
		Description: "Chat information (getChat): type, title, username, description",
	}, bin, func(in BotChatInfoInput) []string {
		args := []string{"bot", "chat", "info"}
		args = appendBool(args, "--full", in.Full)
		return positional(args, in.Chat)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_chat_members_count",
		Description: "Number of members in a chat (getChatMemberCount)",
	}, bin, func(in BotChatMembersCountInput) []string {
		return positional([]string{"bot", "chat", "members-count"}, in.Chat)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_chat_admins",
		Description: "Administrators of a group or channel (getChatAdministrators)",
	}, bin, func(in BotChatAdminsInput) []string {
		return positional([]string{"bot", "chat", "admins"}, in.Chat)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_chat_member",
		Description: "One member's status in a chat (getChatMember)",
	}, bin, func(in BotChatMemberInput) []string {
		return positional([]string{"bot", "chat", "member"}, in.Chat, strconv.FormatInt(in.UserID, 10))
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_file_info",
		Description: "File metadata for a file_id (getFile): size and download path",
	}, bin, func(in BotFileInfoInput) []string {
		return positional([]string{"bot", "file", "info"}, in.FileID)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_file_download",
		Description: "Download a file by file_id to a local path (refused if the path already exists)",
	}, bin, func(in BotFileDownloadInput) []string {
		args := []string{"bot", "file", "download"}
		args = appendString(args, "--out", in.Out)
		return positional(args, in.FileID)
	})
}
