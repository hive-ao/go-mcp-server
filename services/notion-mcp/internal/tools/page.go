// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// PageIDInput is the input of the tools that take one page ID: page_get,
// page_archive and page_restore.
type PageIDInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"page ID (the 32-character id, with or without dashes)"`
}

// PageCreateInput is the input for the page_create tool. Exactly one of
// parent_page and parent_database is given.
type PageCreateInput struct {
	climcp.ProfileInput
	ParentPage     string `json:"parent_page,omitempty" jsonschema:"ID of the page to create the page under"`
	ParentDatabase string `json:"parent_database,omitempty" jsonschema:"ID of the database to add the page to as a row"`
	Title          string `json:"title,omitempty" jsonschema:"page title (put into the title property)"`
	TitleProperty  string `json:"title_property,omitempty" jsonschema:"name of the title property (default: title under a page, Name for a database row — use the database's own title property name if it differs)"`
	Properties     string `json:"properties,omitempty" jsonschema:"property values as a JSON object in the Notion API shape (for example {\"Status\":{\"select\":{\"name\":\"Done\"}}}); needed for a database row's other properties"`
	Children       string `json:"children,omitempty" jsonschema:"page body as a JSON array of Notion block objects"`
}

// PageUpdateInput is the input for the page_update tool.
type PageUpdateInput struct {
	climcp.ProfileInput
	ID            string `json:"id" jsonschema:"page ID"`
	Title         string `json:"title,omitempty" jsonschema:"new title"`
	TitleProperty string `json:"title_property,omitempty" jsonschema:"name of the title property (default title; a database row uses the database's own title property name)"`
	Properties    string `json:"properties,omitempty" jsonschema:"properties to change as a JSON object in the Notion API shape; properties not listed stay as they are"`
}

// PagePropertyInput is the input for the page_property tool.
type PagePropertyInput struct {
	climcp.ProfileInput
	ID         string `json:"id" jsonschema:"page ID"`
	PropertyID string `json:"property_id" jsonschema:"property ID (the id field of the property in page_get, not its name)"`
	Limit      int    `json:"limit,omitempty" jsonschema:"results per request (default: the server's)"`
	Cursor     string `json:"cursor,omitempty" jsonschema:"continue from this position (next_cursor of the previous response)"`
}

func registerPage(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "page_get",
		Description: "Read a Notion page and its properties (not its body — use block_children for the body)." + sharedNote,
	}, bin, func(in PageIDInput) (call, error) {
		id, err := need("id", in.ID)
		return call{args: []string{"page", "get"}, positional: []string{id}}, err
	})

	register(s, &mcp.Tool{
		Name:        "page_create",
		Description: "Create a Notion page under a page (parent_page) or as a row of a database (parent_database). Give a title and/or properties; children adds body blocks. The parent must be shared with the integration.",
	}, bin, func(in PageCreateInput) (call, error) {
		f := flags{}
		f.str("parent-page", in.ParentPage)
		f.str("parent-database", in.ParentDatabase)
		f.str("title", in.Title)
		f.str("title-property", in.TitleProperty)
		if err := f.jsonFlag("properties", in.Properties, '{'); err != nil {
			return call{}, err
		}
		if err := f.jsonFlag("children", in.Children, '['); err != nil {
			return call{}, err
		}
		return call{args: append([]string{"page", "create"}, f...)}, nil
	})

	register(s, &mcp.Tool{
		Name:        "page_update",
		Description: "Change the title or properties of a Notion page. To move it to the trash use page_archive.",
	}, bin, func(in PageUpdateInput) (call, error) {
		id, err := need("id", in.ID)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		f.str("title", in.Title)
		f.str("title-property", in.TitleProperty)
		if err := f.jsonFlag("properties", in.Properties, '{'); err != nil {
			return call{}, err
		}
		return call{args: append([]string{"page", "update"}, f...), positional: []string{id}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "page_property",
		Description: "Read the full value of one page property — needed for relations, rollups and long titles that page_get cuts off." + sharedNote,
	}, bin, func(in PagePropertyInput) (call, error) {
		id, err := need("id", in.ID)
		if err != nil {
			return call{}, err
		}
		prop, err := need("property_id", in.PropertyID)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		f.num("limit", in.Limit)
		f.str("cursor", in.Cursor)
		return call{args: append([]string{"page", "property"}, f...), positional: []string{id, prop}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "page_archive",
		Description: "Archive a Notion page (move it to the trash; page_restore brings it back)." + closedNote,
	}, bin, func(in PageIDInput) (call, error) {
		id, err := need("id", in.ID)
		return call{args: []string{"page", "archive"}, positional: []string{id}}, err
	})

	register(s, &mcp.Tool{
		Name:        "page_restore",
		Description: "Restore an archived Notion page from the trash.",
	}, bin, func(in PageIDInput) (call, error) {
		id, err := need("id", in.ID)
		return call{args: []string{"page", "restore"}, positional: []string{id}}, err
	})
}
