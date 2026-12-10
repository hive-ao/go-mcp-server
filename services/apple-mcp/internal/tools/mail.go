// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// MailMailboxesInput is the input for the mail_mailboxes tool.
type MailMailboxesInput struct{}

// MailListInput is the input for the mail_list tool.
type MailListInput struct {
	Account string `json:"account,omitempty" jsonschema:"account name (omit for the unified inbox)"`
	Mailbox string `json:"mailbox,omitempty" jsonschema:"mailbox name, used with account (default INBOX)"`
	Limit   int    `json:"limit,omitempty" jsonschema:"max messages (1-500, default 20)"`
	Unread  bool   `json:"unread,omitempty" jsonschema:"only unread messages"`
}

// MailGetInput is the input for the mail_get tool.
type MailGetInput struct {
	ID      string `json:"id" jsonschema:"message id returned by mail_list"`
	Account string `json:"account,omitempty" jsonschema:"same account as mail_list"`
	Mailbox string `json:"mailbox,omitempty" jsonschema:"same mailbox as mail_list"`
}

// MailSendInput is the input for the mail_send tool.
type MailSendInput struct {
	To      []string `json:"to" jsonschema:"recipient addresses"`
	CC      []string `json:"cc,omitempty" jsonschema:"cc addresses"`
	Subject string   `json:"subject" jsonschema:"subject"`
	Body    string   `json:"body,omitempty" jsonschema:"plain-text body"`
}

func registerMail(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "mail_mailboxes",
		Description: "List the Mail app's mailboxes per account with unread counts (macOS only; the first use shows a macOS permission dialog)",
	}, bin, func(in MailMailboxesInput) []string {
		return []string{"mail", "mailboxes"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "mail_list",
		Description: "List messages of a Mail mailbox, newest first (unified inbox when no account is given)",
	}, bin, func(in MailListInput) []string {
		args := []string{"mail", "list"}
		args = appendString(args, "--account", in.Account)
		args = appendString(args, "--mailbox", in.Mailbox)
		args = appendInt(args, "--limit", in.Limit)
		return appendBool(args, "--unread", in.Unread)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "mail_get",
		Description: "Read one Mail message with its body; pass the same account/mailbox that mail_list used",
	}, bin, func(in MailGetInput) []string {
		args := []string{"mail", "get", in.ID}
		args = appendString(args, "--account", in.Account)
		return appendString(args, "--mailbox", in.Mailbox)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "mail_send",
		Description: "Send a mail through the Mail app's default account — a sent mail cannot be undone. " +
			"Blocked by default — runs only if the human listed \"mail send\" in the apple-cli allow list (~/.config/hive-cli/allow.yaml)",
	}, bin, func(in MailSendInput) []string {
		args := []string{"mail", "send"}
		args = appendEach(args, "--to", in.To)
		args = appendEach(args, "--cc", in.CC)
		args = append(args, "--subject", in.Subject)
		return appendString(args, "--body", in.Body)
	})
}
