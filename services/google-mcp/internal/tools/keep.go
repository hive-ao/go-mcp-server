// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// KeepNoteListInput is the input for keep_note_list.
type KeepNoteListInput struct {
	climcp.ProfileInput
	Filter    string `json:"filter,omitempty" jsonschema:"filter, e.g. trashed = true"`
	Max       int    `json:"max,omitempty" jsonschema:"max notes (default 25)"`
	PageToken string `json:"page_token,omitempty" jsonschema:"nextPageToken of the previous result"`
}

// KeepNoteInput addresses one note.
type KeepNoteInput struct {
	climcp.ProfileInput
	Note string `json:"note" jsonschema:"note name notes/ID"`
}

// KeepNoteCreateInput is the input for keep_note_create.
type KeepNoteCreateInput struct {
	climcp.ProfileInput
	Title    string   `json:"title,omitempty" jsonschema:"title"`
	Text     string   `json:"text,omitempty" jsonschema:"body text"`
	TextFile string   `json:"text_file,omitempty" jsonschema:"local file to read the body from"`
	Items    []string `json:"items,omitempty" jsonschema:"checklist lines (instead of text)"`
}

// KeepAttachmentInput is the input for keep_note_attachment.
type KeepAttachmentInput struct {
	climcp.ProfileInput
	Attachment string `json:"attachment" jsonschema:"attachment name notes/ID/attachments/ID"`
	Mime       string `json:"mime" jsonschema:"MIME type to download"`
}

func registerKeep(s *mcp.Server, bin string) {
	reg(s, bin, "keep_note_list", "List Google Keep notes."+accountNote, func(in KeepNoteListInput) []string {
		args := appendString([]string{"keep", "note", "list"}, "--filter", in.Filter)
		args = appendInt(args, "--max", in.Max)
		return appendString(args, "--page-token", in.PageToken)
	})
	reg(s, bin, "keep_note_view", "Show one Keep note."+accountNote, func(in KeepNoteInput) []string { return []string{"keep", "note", "view", in.Note} })
	reg(s, bin, "keep_note_create", "Create a Keep note (text or checklist items)."+accountNote, func(in KeepNoteCreateInput) []string {
		args := appendString([]string{"keep", "note", "create"}, "--title", in.Title)
		args = appendString(args, "--text", in.Text)
		args = appendString(args, "--text-file", in.TextFile)
		return appendEach(args, "--item", in.Items)
	})
	regFile(s, bin, "keep_note_attachment", "Download a Keep note attachment; returns the CLI metadata and the content base64-encoded."+accountNote, func(in KeepAttachmentInput) []string {
		return []string{"keep", "note", "attachment", in.Attachment, "--mime", in.Mime}
	})
	reg(s, bin, "keep_note_delete", "Delete a Keep note (Keep has no trash)."+blocked+accountNote, func(in KeepNoteInput) []string { return []string{"keep", "note", "delete", in.Note} })
}
