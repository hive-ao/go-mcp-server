// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// OneNoteNotebooksInput is the input for onenote_notebooks.
type OneNoteNotebooksInput struct {
	Limit int `json:"limit,omitempty" jsonschema:"max notebooks (default 50)"`
}

// OneNoteNotebookCreateInput is the input for onenote_notebook_create.
type OneNoteNotebookCreateInput struct {
	Name string `json:"name" jsonschema:"new notebook name"`
}

// OneNoteSectionsInput is the input for onenote_sections.
type OneNoteSectionsInput struct {
	Notebook string `json:"notebook,omitempty" jsonschema:"notebook ID (default: all notebooks)"`
	Limit    int    `json:"limit,omitempty" jsonschema:"max sections (default 50)"`
}

// OneNoteSectionCreateInput is the input for onenote_section_create.
type OneNoteSectionCreateInput struct {
	NotebookID string `json:"notebook_id" jsonschema:"notebook ID"`
	Name       string `json:"name" jsonschema:"new section name"`
}

// OneNotePagesInput is the input for onenote_pages.
type OneNotePagesInput struct {
	Section string `json:"section,omitempty" jsonschema:"section ID (default: all sections)"`
	Limit   int    `json:"limit,omitempty" jsonschema:"max pages, newest first (default 25)"`
}

// OneNotePageInput is the input for onenote_page_view.
type OneNotePageInput struct {
	ID string `json:"id" jsonschema:"page ID"`
}

// OneNotePageCreateInput is the input for onenote_page_create.
type OneNotePageCreateInput struct {
	SectionID string `json:"section_id" jsonschema:"section ID"`
	Title     string `json:"title" jsonschema:"page title"`
	Body      string `json:"body,omitempty" jsonschema:"page content (plain text, or HTML when html is true)"`
	HTML      bool   `json:"html,omitempty" jsonschema:"the body is HTML"`
}

// OneNotePageAppendInput is the input for onenote_page_append.
type OneNotePageAppendInput struct {
	ID   string `json:"id" jsonschema:"page ID"`
	Body string `json:"body" jsonschema:"content added at the end (existing content stays)"`
	HTML bool   `json:"html,omitempty" jsonschema:"the body is HTML"`
}

func registerOneNote(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{Name: "onenote_notebooks", Description: "List OneNote notebooks"}, bin,
		func(in OneNoteNotebooksInput) []string {
			return appendInt([]string{"onenote", "notebooks"}, "--limit", in.Limit)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "onenote_notebook_create", Description: "Create a OneNote notebook"}, bin,
		func(in OneNoteNotebookCreateInput) []string {
			return []string{"onenote", "notebook", "create", in.Name}
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "onenote_sections", Description: "List OneNote sections (one notebook with notebook)"}, bin,
		func(in OneNoteSectionsInput) []string {
			args := appendString([]string{"onenote", "sections"}, "--notebook", in.Notebook)
			return appendInt(args, "--limit", in.Limit)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "onenote_section_create", Description: "Create a OneNote section in a notebook"}, bin,
		func(in OneNoteSectionCreateInput) []string {
			return []string{"onenote", "section", "create", in.NotebookID, in.Name}
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "onenote_pages", Description: "List OneNote pages, newest first (one section with section)"}, bin,
		func(in OneNotePagesInput) []string {
			args := appendString([]string{"onenote", "pages"}, "--section", in.Section)
			return appendInt(args, "--limit", in.Limit)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "onenote_page_view", Description: "Read a OneNote page's content as HTML"}, bin,
		func(in OneNotePageInput) []string { return []string{"onenote", "page", "view", in.ID} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "onenote_page_create", Description: "Create a page in a OneNote section"}, bin,
		func(in OneNotePageCreateInput) []string {
			args := []string{"onenote", "page", "create", in.SectionID, "--title", in.Title}
			args = appendString(args, "--body", in.Body)
			return appendBool(args, "--html", in.HTML)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "onenote_page_append", Description: "Append content to the end of a OneNote page (existing content stays)"}, bin,
		func(in OneNotePageAppendInput) []string {
			args := []string{"onenote", "page", "append", in.ID, "--body", in.Body}
			return appendBool(args, "--html", in.HTML)
		})
}
