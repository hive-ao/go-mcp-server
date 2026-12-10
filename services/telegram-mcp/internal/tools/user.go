// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const peerDesc = "me, @username, +phone (in contacts), or a numeric id from user_dialogs (groups -id, channels/supergroups -100…)"

// UserMeInput is the input for the user_me tool.
type UserMeInput struct{ climcp.ProfileInput }

// UserDialogsInput is the input for the user_dialogs tool.
type UserDialogsInput struct {
	climcp.ProfileInput
	Limit int `json:"limit,omitempty" jsonschema:"max conversations (1-100, default 20)"`
}

// UserHistoryInput is the input for the user_history tool.
type UserHistoryInput struct {
	climcp.ProfileInput
	Peer   string `json:"peer" jsonschema:"me, @username, +phone (in contacts), or a numeric id from user_dialogs (groups -id, channels/supergroups -100…)"`
	Limit  int    `json:"limit,omitempty" jsonschema:"max messages (1-100, default 20)"`
	Before int    `json:"before,omitempty" jsonschema:"only messages older than this message id"`
}

// UserSendInput is the input for the user_send tool.
type UserSendInput struct {
	climcp.ProfileInput
	Peer      string `json:"peer" jsonschema:"me, @username, +phone (in contacts), or a numeric id from user_dialogs (groups -id, channels/supergroups -100…)"`
	Text      string `json:"text" jsonschema:"message text"`
	ReplyTo   int    `json:"reply_to,omitempty" jsonschema:"message id to reply to"`
	Silent    bool   `json:"silent,omitempty" jsonschema:"send without a notification"`
	NoPreview bool   `json:"no_preview,omitempty" jsonschema:"disable the link preview"`
}

// UserSearchInput is the input for the user_search tool.
type UserSearchInput struct {
	climcp.ProfileInput
	Query string `json:"query" jsonschema:"text to search for"`
	In    string `json:"in,omitempty" jsonschema:"search only inside this conversation (a peer)"`
	Limit int    `json:"limit,omitempty" jsonschema:"max messages (1-100, default 20)"`
}

// UserContactsInput is the input for the user_contacts tool.
type UserContactsInput struct{ climcp.ProfileInput }

// UserResolveInput is the input for the user_resolve tool.
type UserResolveInput struct {
	climcp.ProfileInput
	Peer string `json:"peer" jsonschema:"me, @username, +phone (in contacts), or a numeric id from user_dialogs (groups -id, channels/supergroups -100…)"`
}

func registerUser(s *mcp.Server, bin string) {
	const note = " Account API (MTProto) — uses the profile's api id/hash and login session; sends are rate-limited and Telegram may restrict an account used for automation, so never send in bulk"

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "user_me",
		Description: "The logged-in account's own information." + note,
	}, bin, func(in UserMeInput) []string {
		return []string{"user", "me"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "user_dialogs",
		Description: "List the account's conversations (id, title, unread count)." + note,
	}, bin, func(in UserDialogsInput) []string {
		return appendInt([]string{"user", "dialogs"}, "--limit", in.Limit)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "user_history",
		Description: "Read a conversation's messages, newest first; page back with `before`." + note,
	}, bin, func(in UserHistoryInput) []string {
		args := []string{"user", "history"}
		args = appendInt(args, "--limit", in.Limit)
		args = appendInt(args, "--before", in.Before)
		return positional(args, in.Peer)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "user_send",
		Description: "Send a message as the account itself (not a bot); it cannot be unsent through this server." + note,
	}, bin, func(in UserSendInput) []string {
		args := []string{"user", "send"}
		args = appendInt(args, "--reply-to", in.ReplyTo)
		args = appendBool(args, "--silent", in.Silent)
		args = appendBool(args, "--no-preview", in.NoPreview)
		return positional(args, in.Peer, in.Text)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "user_search",
		Description: "Search messages across conversations, or inside one with `in`." + note,
	}, bin, func(in UserSearchInput) []string {
		args := []string{"user", "search"}
		args = appendString(args, "--in", in.In)
		args = appendInt(args, "--limit", in.Limit)
		return positional(args, in.Query)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "user_contacts",
		Description: "List the account's contacts." + note,
	}, bin, func(in UserContactsInput) []string {
		return []string{"user", "contacts"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "user_resolve",
		Description: "Resolve a peer (@username, +phone, id) to its id, type and name." + note,
	}, bin, func(in UserResolveInput) []string {
		return positional([]string{"user", "resolve"}, in.Peer)
	})
}
