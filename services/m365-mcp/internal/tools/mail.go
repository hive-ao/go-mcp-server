// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// MailFoldersInput is the input for mail_folders.
type MailFoldersInput struct {
	Limit int `json:"limit,omitempty" jsonschema:"max folders (default 50)"`
}

// MailFolderCreateInput is the input for mail_folder_create.
type MailFolderCreateInput struct {
	Name   string `json:"name" jsonschema:"new folder name"`
	Parent string `json:"parent,omitempty" jsonschema:"parent folder ID or name (default: top level)"`
}

// MailListInput is the input for mail_list.
type MailListInput struct {
	Folder string `json:"folder,omitempty" jsonschema:"folder ID or inbox|drafts|sentitems|archive|junkemail (default: all)"`
	Search string `json:"search,omitempty" jsonschema:"search text (Graph $search)"`
	Filter string `json:"filter,omitempty" jsonschema:"OData $filter expression"`
	Unread bool   `json:"unread,omitempty" jsonschema:"only unread messages"`
	Limit  int    `json:"limit,omitempty" jsonschema:"max messages, newest first (default 25)"`
}

// MailIDInput is the input for tools that address one message or draft.
type MailIDInput struct {
	ID string `json:"id" jsonschema:"message or draft ID"`
}

// MailMessageFields are the fields shared by mail_draft_create, mail_draft_update and mail_send.
type MailMessageFields struct {
	To         []string `json:"to,omitempty" jsonschema:"recipient addresses"`
	Cc         []string `json:"cc,omitempty" jsonschema:"cc addresses"`
	Bcc        []string `json:"bcc,omitempty" jsonschema:"bcc addresses"`
	Subject    string   `json:"subject,omitempty" jsonschema:"subject"`
	Body       string   `json:"body,omitempty" jsonschema:"body text (plain text, or HTML when html is true)"`
	HTML       bool     `json:"html,omitempty" jsonschema:"the body is HTML"`
	Importance string   `json:"importance,omitempty" jsonschema:"low | normal | high"`
}

func (m MailMessageFields) args(args []string) []string {
	args = appendEach(args, "--to", m.To)
	args = appendEach(args, "--cc", m.Cc)
	args = appendEach(args, "--bcc", m.Bcc)
	args = appendString(args, "--subject", m.Subject)
	args = appendString(args, "--body", m.Body)
	args = appendBool(args, "--html", m.HTML)
	return appendString(args, "--importance", m.Importance)
}

// MailDraftUpdateInput is the input for mail_draft_update.
type MailDraftUpdateInput struct {
	MailIDInput
	MailMessageFields
}

// MailReplyInput is the input for mail_reply.
type MailReplyInput struct {
	MailIDInput
	All     bool   `json:"all,omitempty" jsonschema:"reply to all"`
	Comment string `json:"comment,omitempty" jsonschema:"text placed above the quoted message"`
}

// MailSendInput is the input for mail_send.
type MailSendInput struct {
	MailMessageFields
	NoSaveSent bool `json:"no_save_sent,omitempty" jsonschema:"do not keep a copy in Sent Items"`
}

// MailMarkInput is the input for mail_mark.
type MailMarkInput struct {
	MailIDInput
	Read   bool `json:"read,omitempty" jsonschema:"mark as read"`
	Unread bool `json:"unread,omitempty" jsonschema:"mark as unread"`
}

// MailMoveInput is the input for mail_move.
type MailMoveInput struct {
	MailIDInput
	To string `json:"to" jsonschema:"destination folder ID or archive|inbox|..."`
}

const blocked = " Blocked by default — runs only when a person has allowed it in ~/.config/hive-cli/allow.yaml (m365-cli list)."

func registerMail(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{Name: "mail_folders", Description: "List mail folders"}, bin,
		func(in MailFoldersInput) []string { return appendInt([]string{"mail", "folders"}, "--limit", in.Limit) })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "mail_folder_create", Description: "Create a mail folder"}, bin,
		func(in MailFolderCreateInput) []string {
			return appendString([]string{"mail", "folder", "create", in.Name}, "--parent", in.Parent)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "mail_list", Description: "List messages, newest first, optionally by folder, search text or filter"}, bin,
		func(in MailListInput) []string {
			args := appendString([]string{"mail", "list"}, "--folder", in.Folder)
			args = appendString(args, "--search", in.Search)
			args = appendString(args, "--filter", in.Filter)
			args = appendBool(args, "--unread", in.Unread)
			return appendInt(args, "--limit", in.Limit)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "mail_view", Description: "Read one message with its body"}, bin,
		func(in MailIDInput) []string { return []string{"mail", "view", in.ID} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "mail_attachments", Description: "List a message's attachments (metadata only)"}, bin,
		func(in MailIDInput) []string { return []string{"mail", "attachments", in.ID} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "mail_draft_create", Description: "Save a draft (does not send)"}, bin,
		func(in MailMessageFields) []string { return in.args([]string{"mail", "draft", "create"}) })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "mail_draft_update", Description: "Change a draft (only the fields given)"}, bin,
		func(in MailDraftUpdateInput) []string { return in.args([]string{"mail", "draft", "update", in.ID}) })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "mail_draft_send", Description: "Send a saved draft. A sent mail cannot be recalled." + blocked}, bin,
		func(in MailIDInput) []string { return []string{"mail", "draft", "send", in.ID} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "mail_reply", Description: "Create a reply draft (does not send; use mail_draft_send)"}, bin,
		func(in MailReplyInput) []string {
			args := appendBool([]string{"mail", "reply", in.ID}, "--all", in.All)
			return appendString(args, "--comment", in.Comment)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "mail_send", Description: "Send a mail right away. A sent mail cannot be recalled." + blocked}, bin,
		func(in MailSendInput) []string {
			return appendBool(in.args([]string{"mail", "send"}), "--no-save-sent", in.NoSaveSent)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "mail_mark", Description: "Mark a message read or unread"}, bin,
		func(in MailMarkInput) []string {
			args := appendBool([]string{"mail", "mark", in.ID}, "--read", in.Read)
			return appendBool(args, "--unread", in.Unread)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "mail_move", Description: "Move a message to another folder"}, bin,
		func(in MailMoveInput) []string { return []string{"mail", "move", in.ID, "--to", in.To} })
}
