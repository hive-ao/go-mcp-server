// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// GmailNoInput is the input of tools without parameters.
type GmailNoInput struct{ climcp.ProfileInput }

// GmailListInput is the input of the list tools (messages, threads, drafts).
type GmailListInput struct {
	climcp.ProfileInput
	Query            string   `json:"query,omitempty" jsonschema:"Gmail search expression, e.g. is:unread from:a@x.com newer_than:7d"`
	Labels           []string `json:"labels,omitempty" jsonschema:"only items with these label IDs, e.g. INBOX"`
	Max              int      `json:"max,omitempty" jsonschema:"max items (default 20)"`
	PageToken        string   `json:"page_token,omitempty" jsonschema:"nextPageToken of the previous result"`
	IncludeSpamTrash bool     `json:"include_spam_trash,omitempty" jsonschema:"include spam and trash"`
}

func (in GmailListInput) args(args []string) []string {
	args = appendString(args, "--query", in.Query)
	args = appendEach(args, "--label", in.Labels)
	args = appendInt(args, "--max", in.Max)
	args = appendString(args, "--page-token", in.PageToken)
	return appendBool(args, "--include-spam-trash", in.IncludeSpamTrash)
}

// GmailMessageListInput is the input for gmail_message_list.
type GmailMessageListInput struct {
	GmailListInput
	Details bool `json:"details,omitempty" jsonschema:"also fetch From/Subject/Date per message (one call each)"`
}

// GmailIDInput addresses one Gmail object by ID.
type GmailIDInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"message, thread, draft or label ID"`
}

// GmailViewInput is the input for gmail_message_view and gmail_thread_view.
type GmailViewInput struct {
	GmailIDInput
	Format string `json:"format,omitempty" jsonschema:"full (default) | metadata | minimal | raw (messages only)"`
}

// GmailModifyInput is the input for the label-changing tools.
type GmailModifyInput struct {
	GmailIDInput
	AddLabels    []string `json:"add_labels,omitempty" jsonschema:"label IDs to add (STARRED, ...)"`
	RemoveLabels []string `json:"remove_labels,omitempty" jsonschema:"label IDs to remove (UNREAD marks read, INBOX archives)"`
}

// GmailAttachmentInput is the input for gmail_message_attachment.
type GmailAttachmentInput struct {
	climcp.ProfileInput
	MessageID    string `json:"message_id" jsonschema:"message ID"`
	AttachmentID string `json:"attachment_id" jsonschema:"attachment ID from gmail_message_attachments"`
}

// GmailLabelNameInput is the input for gmail_label_create.
type GmailLabelNameInput struct {
	climcp.ProfileInput
	Name string `json:"name" jsonschema:"label name"`
}

// GmailLabelUpdateInput is the input for gmail_label_update.
type GmailLabelUpdateInput struct {
	GmailIDInput
	Name string `json:"name" jsonschema:"new label name"`
}

// GmailCompose are the fields shared by gmail_send and the draft tools.
type GmailCompose struct {
	climcp.ProfileInput
	To               []string `json:"to,omitempty" jsonschema:"recipients"`
	Cc               []string `json:"cc,omitempty" jsonschema:"cc"`
	Bcc              []string `json:"bcc,omitempty" jsonschema:"bcc"`
	From             string   `json:"from,omitempty" jsonschema:"sender alias (default: the account address)"`
	Subject          string   `json:"subject,omitempty" jsonschema:"subject"`
	Body             string   `json:"body,omitempty" jsonschema:"plain-text body"`
	HTML             string   `json:"html,omitempty" jsonschema:"HTML body"`
	Attach           []string `json:"attach,omitempty" jsonschema:"local file paths to attach"`
	ReplyToMessageID string   `json:"reply_to_message,omitempty" jsonschema:"reply to this message ID (fills thread, Re: subject and recipient)"`
	ThreadID         string   `json:"thread_id,omitempty" jsonschema:"attach to this thread"`
}

func (c GmailCompose) args(args []string) []string {
	args = appendEach(args, "--to", c.To)
	args = appendEach(args, "--cc", c.Cc)
	args = appendEach(args, "--bcc", c.Bcc)
	args = appendString(args, "--from", c.From)
	args = appendString(args, "--subject", c.Subject)
	args = appendString(args, "--body", c.Body)
	args = appendString(args, "--html", c.HTML)
	args = appendEach(args, "--attach", c.Attach)
	args = appendString(args, "--reply-to-message", c.ReplyToMessageID)
	return appendString(args, "--thread-id", c.ThreadID)
}

// GmailDraftUpdateInput is the input for gmail_draft_update.
type GmailDraftUpdateInput struct {
	DraftID string `json:"id" jsonschema:"draft ID"`
	GmailCompose
}

func registerGmail(s *mcp.Server, bin string) {
	reg(s, bin, "gmail_profile", "Show the mailbox address and message/thread counts", func(GmailNoInput) []string { return []string{"gmail", "profile"} })

	reg(s, bin, "gmail_label_list", "List Gmail labels", func(GmailNoInput) []string { return []string{"gmail", "label", "list"} })
	reg(s, bin, "gmail_label_view", "Show one label with message and unread counts", func(in GmailIDInput) []string { return []string{"gmail", "label", "view", in.ID} })
	reg(s, bin, "gmail_label_create", "Create a label", func(in GmailLabelNameInput) []string { return []string{"gmail", "label", "create", in.Name} })
	reg(s, bin, "gmail_label_update", "Rename a label", func(in GmailLabelUpdateInput) []string {
		return []string{"gmail", "label", "update", in.ID, "--name", in.Name}
	})
	reg(s, bin, "gmail_label_delete", "Delete a label (it leaves every message)."+blocked, func(in GmailIDInput) []string { return []string{"gmail", "label", "delete", in.ID} })

	reg(s, bin, "gmail_message_list", "List messages (IDs; details=true adds sender, subject, date)", func(in GmailMessageListInput) []string {
		return appendBool(in.args([]string{"gmail", "message", "list"}), "--details", in.Details)
	})
	reg(s, bin, "gmail_message_view", "Read one message: headers, body text, attachment list", func(in GmailViewInput) []string {
		return appendString([]string{"gmail", "message", "view", in.ID}, "--format", in.Format)
	})
	reg(s, bin, "gmail_message_modify", "Add and remove labels on a message (read, archive, star)", func(in GmailModifyInput) []string {
		args := appendEach([]string{"gmail", "message", "modify", in.ID}, "--add-label", in.AddLabels)
		return appendEach(args, "--remove-label", in.RemoveLabels)
	})
	reg(s, bin, "gmail_message_trash", "Move a message to the trash (recoverable for 30 days)", func(in GmailIDInput) []string { return []string{"gmail", "message", "trash", in.ID} })
	reg(s, bin, "gmail_message_untrash", "Restore a message from the trash", func(in GmailIDInput) []string { return []string{"gmail", "message", "untrash", in.ID} })
	reg(s, bin, "gmail_message_attachments", "List the attachments of a message", func(in GmailIDInput) []string { return []string{"gmail", "message", "attachments", in.ID} })
	regFile(s, bin, "gmail_message_attachment", "Download one attachment; returns the CLI metadata and the content base64-encoded", func(in GmailAttachmentInput) []string {
		return []string{"gmail", "message", "attachment", in.MessageID, in.AttachmentID}
	})
	reg(s, bin, "gmail_message_delete", "Permanently delete a message, bypassing the trash."+blocked, func(in GmailIDInput) []string { return []string{"gmail", "message", "delete", in.ID} })

	reg(s, bin, "gmail_thread_list", "List threads (conversations)", func(in GmailListInput) []string { return in.args([]string{"gmail", "thread", "list"}) })
	reg(s, bin, "gmail_thread_view", "Read a thread with its messages", func(in GmailViewInput) []string {
		return appendString([]string{"gmail", "thread", "view", in.ID}, "--format", in.Format)
	})
	reg(s, bin, "gmail_thread_modify", "Add and remove labels on every message of a thread", func(in GmailModifyInput) []string {
		args := appendEach([]string{"gmail", "thread", "modify", in.ID}, "--add-label", in.AddLabels)
		return appendEach(args, "--remove-label", in.RemoveLabels)
	})

	reg(s, bin, "gmail_draft_list", "List drafts", func(in GmailListInput) []string { return in.args([]string{"gmail", "draft", "list"}) })
	reg(s, bin, "gmail_draft_view", "Show one draft", func(in GmailIDInput) []string { return []string{"gmail", "draft", "view", in.ID} })
	reg(s, bin, "gmail_draft_create", "Create a draft (does not send). The safe way to write mail: review it, then a person sends it", func(in GmailCompose) []string {
		return in.args([]string{"gmail", "draft", "create"})
	})
	reg(s, bin, "gmail_draft_update", "Replace the whole content of a draft (does not send)", func(in GmailDraftUpdateInput) []string {
		return in.args([]string{"gmail", "draft", "update", in.DraftID})
	})
	reg(s, bin, "gmail_draft_send", "Send a draft. A sent mail cannot be recalled."+blocked, func(in GmailIDInput) []string { return []string{"gmail", "draft", "send", in.ID} })
	reg(s, bin, "gmail_draft_delete", "Delete a draft."+blocked, func(in GmailIDInput) []string { return []string{"gmail", "draft", "delete", in.ID} })

	reg(s, bin, "gmail_send", "Compose and send a mail at once. A sent mail cannot be recalled."+blocked, func(in GmailCompose) []string {
		return in.args([]string{"gmail", "send"})
	})
}
