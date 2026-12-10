// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"strconv"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const chatDesc = "chat id (negative for groups, -100… for channels/supergroups) or @channelusername"

// BotMeInput is the input for the bot_me tool.
type BotMeInput struct{ climcp.ProfileInput }

// BotSendInput is the input for the bot_send tool.
type BotSendInput struct {
	climcp.ProfileInput
	Chat        string `json:"chat" jsonschema:"chat id (negative for groups, -100… for channels/supergroups) or @channelusername"`
	Text        string `json:"text" jsonschema:"message text"`
	ParseMode   string `json:"parse_mode,omitempty" jsonschema:"HTML or MarkdownV2"`
	ReplyTo     int64  `json:"reply_to,omitempty" jsonschema:"message id to reply to"`
	Thread      int64  `json:"thread,omitempty" jsonschema:"forum topic message_thread_id"`
	Silent      bool   `json:"silent,omitempty" jsonschema:"send without a notification"`
	NoPreview   bool   `json:"no_preview,omitempty" jsonschema:"disable the link preview"`
	Protect     bool   `json:"protect,omitempty" jsonschema:"forbid forwarding and saving"`
	ReplyMarkup string `json:"reply_markup,omitempty" jsonschema:"reply_markup JSON (inline keyboard etc.)"`
}

// BotSendFileInput is the input for the bot_send_file tool.
type BotSendFileInput struct {
	climcp.ProfileInput
	Chat      string `json:"chat" jsonschema:"chat id (negative for groups, -100… for channels/supergroups) or @channelusername"`
	File      string `json:"file" jsonschema:"local file path, an existing Telegram file_id, or an http(s) URL"`
	Kind      string `json:"kind,omitempty" jsonschema:"document (default), photo, video, audio, voice or animation"`
	Caption   string `json:"caption,omitempty" jsonschema:"caption"`
	ParseMode string `json:"parse_mode,omitempty" jsonschema:"HTML or MarkdownV2"`
	Silent    bool   `json:"silent,omitempty" jsonschema:"send without a notification"`
	ReplyTo   int64  `json:"reply_to,omitempty" jsonschema:"message id to reply to"`
}

// BotEditInput is the input for the bot_edit tool.
type BotEditInput struct {
	climcp.ProfileInput
	Chat      string `json:"chat" jsonschema:"chat id (negative for groups, -100… for channels/supergroups) or @channelusername"`
	MessageID int64  `json:"message_id" jsonschema:"id of the message to edit (sent by this bot)"`
	Text      string `json:"text" jsonschema:"new text"`
	ParseMode string `json:"parse_mode,omitempty" jsonschema:"HTML or MarkdownV2"`
}

// BotForwardInput is the input for the bot_forward tool.
type BotForwardInput struct {
	climcp.ProfileInput
	ToChat    string `json:"to_chat" jsonschema:"destination chat id or @channelusername"`
	FromChat  string `json:"from_chat" jsonschema:"source chat id or @channelusername"`
	MessageID int64  `json:"message_id" jsonschema:"id of the message to forward"`
	Silent    bool   `json:"silent,omitempty" jsonschema:"forward without a notification"`
}

// BotActionInput is the input for the bot_action tool.
type BotActionInput struct {
	climcp.ProfileInput
	Chat   string `json:"chat" jsonschema:"chat id (negative for groups, -100… for channels/supergroups) or @channelusername"`
	Action string `json:"action" jsonschema:"typing, upload_photo, record_video, upload_video, record_voice, upload_voice, upload_document, find_location or choose_sticker"`
}

// BotPinInput is the input for the bot_pin tool.
type BotPinInput struct {
	climcp.ProfileInput
	Chat      string `json:"chat" jsonschema:"chat id (negative for groups, -100… for channels/supergroups) or @channelusername"`
	MessageID int64  `json:"message_id" jsonschema:"id of the message to pin"`
	Silent    bool   `json:"silent,omitempty" jsonschema:"pin without a notification"`
}

// BotUnpinInput is the input for the bot_unpin tool.
type BotUnpinInput struct {
	climcp.ProfileInput
	Chat      string `json:"chat" jsonschema:"chat id (negative for groups, -100… for channels/supergroups) or @channelusername"`
	MessageID int64  `json:"message_id,omitempty" jsonschema:"id of the message to unpin (omit for the most recent pinned message)"`
}

// BotDeleteInput is the input for the bot_delete tool.
type BotDeleteInput struct {
	climcp.ProfileInput
	Chat      string `json:"chat" jsonschema:"chat id (negative for groups, -100… for channels/supergroups) or @channelusername"`
	MessageID int64  `json:"message_id" jsonschema:"id of the message to delete"`
}

// BotUpdatesInput is the input for the bot_updates tool.
type BotUpdatesInput struct {
	climcp.ProfileInput
	Offset  int64    `json:"offset,omitempty" jsonschema:"fetch from this update_id; earlier updates are acknowledged and dropped by Telegram"`
	Limit   int      `json:"limit,omitempty" jsonschema:"max updates (1-100, default 100)"`
	Timeout int      `json:"timeout,omitempty" jsonschema:"seconds to wait for new updates (long poll)"`
	Allowed []string `json:"allowed,omitempty" jsonschema:"update kinds to receive (message, callback_query …)"`
}

// BotWebhookSetInput is the input for the bot_webhook_set tool.
type BotWebhookSetInput struct {
	climcp.ProfileInput
	URL            string   `json:"url" jsonschema:"HTTPS URL Telegram posts updates to"`
	SecretToken    string   `json:"secret_token,omitempty" jsonschema:"value sent in the X-Telegram-Bot-Api-Secret-Token header"`
	MaxConnections int      `json:"max_connections,omitempty" jsonschema:"simultaneous connections (1-100)"`
	Allowed        []string `json:"allowed,omitempty" jsonschema:"update kinds to receive"`
	DropPending    bool     `json:"drop_pending,omitempty" jsonschema:"drop pending updates"`
}

// BotWebhookInfoInput is the input for the bot_webhook_info tool.
type BotWebhookInfoInput struct{ climcp.ProfileInput }

func registerBot(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_me",
		Description: "Bot API getMe: the bot's own id, name and username (also a quick check that the bot token works)",
	}, bin, func(in BotMeInput) []string {
		return []string{"bot", "me"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_send",
		Description: "Send a text message as the bot (Bot API sendMessage). A sent message cannot be recalled by the sender except through bot_delete, which is closed by default",
	}, bin, func(in BotSendInput) []string {
		args := []string{"bot", "send"}
		args = appendString(args, "--parse-mode", in.ParseMode)
		args = appendInt64(args, "--reply-to", in.ReplyTo)
		args = appendInt64(args, "--thread", in.Thread)
		args = appendBool(args, "--silent", in.Silent)
		args = appendBool(args, "--no-preview", in.NoPreview)
		args = appendBool(args, "--protect", in.Protect)
		args = appendString(args, "--reply-markup", in.ReplyMarkup)
		return positional(args, in.Chat, in.Text)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_send_file",
		Description: "Send a file as the bot (document, photo, video, audio, voice or animation) from a local path, a file_id or a URL",
	}, bin, func(in BotSendFileInput) []string {
		args := []string{"bot", "send-file"}
		args = appendString(args, "--kind", in.Kind)
		args = appendString(args, "--caption", in.Caption)
		args = appendString(args, "--parse-mode", in.ParseMode)
		args = appendBool(args, "--silent", in.Silent)
		args = appendInt64(args, "--reply-to", in.ReplyTo)
		return positional(args, in.Chat, in.File)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_edit",
		Description: "Edit the text of a message the bot sent (Bot API editMessageText)",
	}, bin, func(in BotEditInput) []string {
		args := []string{"bot", "edit"}
		args = appendString(args, "--parse-mode", in.ParseMode)
		return positional(args, in.Chat, strconv.FormatInt(in.MessageID, 10), in.Text)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_forward",
		Description: "Forward a message from one chat to another as the bot",
	}, bin, func(in BotForwardInput) []string {
		args := []string{"bot", "forward"}
		args = appendBool(args, "--silent", in.Silent)
		return positional(args, in.ToChat, in.FromChat, strconv.FormatInt(in.MessageID, 10))
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_action",
		Description: "Show a chat action such as \"typing\" for a few seconds (sendChatAction)",
	}, bin, func(in BotActionInput) []string {
		return positional([]string{"bot", "action"}, in.Chat, in.Action)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_pin",
		Description: "Pin a message in a chat (the bot needs the pin right)",
	}, bin, func(in BotPinInput) []string {
		args := []string{"bot", "pin"}
		args = appendBool(args, "--silent", in.Silent)
		return positional(args, in.Chat, strconv.FormatInt(in.MessageID, 10))
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_unpin",
		Description: "Unpin a message (or the most recent pinned message when message_id is omitted)",
	}, bin, func(in BotUnpinInput) []string {
		pos := []string{in.Chat}
		if in.MessageID != 0 {
			pos = append(pos, strconv.FormatInt(in.MessageID, 10))
		}
		return positional([]string{"bot", "unpin"}, pos...)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "bot_delete",
		Description: "Delete a message (Bot API deleteMessage). Closed by default — irreversible, so it runs only if a person allowed `bot delete` in " +
			"~/.config/hive-cli/allow.yaml; otherwise the CLI refuses (code not_allowed). Never edit that file yourself; relay the refusal",
	}, bin, func(in BotDeleteInput) []string {
		return positional([]string{"bot", "delete"}, in.Chat, strconv.FormatInt(in.MessageID, 10))
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "bot_updates",
		Description: "Fetch incoming updates with getUpdates (messages, callbacks sent to the bot). Fetching with an offset acknowledges and drops earlier updates on Telegram's side. " +
			"Fails while a webhook is set",
	}, bin, func(in BotUpdatesInput) []string {
		args := []string{"bot", "updates"}
		args = appendInt64(args, "--offset", in.Offset)
		args = appendInt(args, "--limit", in.Limit)
		args = appendInt(args, "--timeout", in.Timeout)
		if len(in.Allowed) > 0 {
			args = append(args, "--allowed", joinComma(in.Allowed))
		}
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_webhook_set",
		Description: "Register the bot's webhook URL (setWebhook). There is no unset tool — removing a webhook is left to a person",
	}, bin, func(in BotWebhookSetInput) []string {
		args := []string{"bot", "webhook", "set"}
		args = appendString(args, "--secret-token", in.SecretToken)
		args = appendInt(args, "--max-connections", in.MaxConnections)
		if len(in.Allowed) > 0 {
			args = append(args, "--allowed", joinComma(in.Allowed))
		}
		args = appendBool(args, "--drop-pending", in.DropPending)
		return positional(args, in.URL)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "bot_webhook_info",
		Description: "Webhook status (getWebhookInfo): URL, pending update count, last error",
	}, bin, func(in BotWebhookInfoInput) []string {
		return []string{"bot", "webhook", "info"}
	})
}
