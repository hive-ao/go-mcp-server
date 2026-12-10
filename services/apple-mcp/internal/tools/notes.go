// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// NotesFoldersInput is the input for the notes_folders tool.
type NotesFoldersInput struct{}

// NotesListInput is the input for the notes_list tool.
type NotesListInput struct {
	Folder string `json:"folder,omitempty" jsonschema:"folder name (omit for all folders)"`
	Limit  int    `json:"limit,omitempty" jsonschema:"max notes (1-500, default 50)"`
}

// NotesGetInput is the input for the notes_get tool.
type NotesGetInput struct {
	ID string `json:"id" jsonschema:"note id returned by notes_list"`
}

// NotesCreateInput is the input for the notes_create tool.
type NotesCreateInput struct {
	Folder string `json:"folder,omitempty" jsonschema:"folder name (default: first folder)"`
	Title  string `json:"title" jsonschema:"note title (becomes the first line)"`
	Body   string `json:"body,omitempty" jsonschema:"plain-text body"`
}

// NotesAppendInput is the input for the notes_append tool.
type NotesAppendInput struct {
	ID   string `json:"id" jsonschema:"note id returned by notes_list"`
	Text string `json:"text" jsonschema:"text to append at the end of the note"`
}

func registerNotes(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "notes_folders",
		Description: "List the Notes app's folders with note counts (macOS only; the first use shows a macOS permission dialog)",
	}, bin, func(in NotesFoldersInput) []string {
		return []string{"notes", "folders"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "notes_list",
		Description: "List notes (name, folder, modified time, id)",
	}, bin, func(in NotesListInput) []string {
		args := []string{"notes", "list"}
		args = appendString(args, "--folder", in.Folder)
		return appendInt(args, "--limit", in.Limit)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "notes_get",
		Description: "Read one note (text and HTML body)",
	}, bin, func(in NotesGetInput) []string {
		return []string{"notes", "get", in.ID}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "notes_create",
		Description: "Create a new note",
	}, bin, func(in NotesCreateInput) []string {
		args := []string{"notes", "create", "--title", in.Title}
		args = appendString(args, "--folder", in.Folder)
		return appendString(args, "--body", in.Body)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "notes_append",
		Description: "Append text to the end of an existing note",
	}, bin, func(in NotesAppendInput) []string {
		return []string{"notes", "append", in.ID, "--text", in.Text}
	})
}
