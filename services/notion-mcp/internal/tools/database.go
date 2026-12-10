// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DatabaseIDInput is the input of the tools that take one database ID:
// database_get, database_archive and database_restore.
type DatabaseIDInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"database ID"`
}

// DatabaseQueryInput is the input for the database_query tool.
type DatabaseQueryInput struct {
	climcp.ProfileInput
	Paging
	ID     string `json:"id" jsonschema:"database ID"`
	Filter string `json:"filter,omitempty" jsonschema:"filter as a JSON object, exactly as the Notion API's filter (for example {\"property\":\"Status\",\"select\":{\"equals\":\"Done\"}})"`
	Sorts  string `json:"sorts,omitempty" jsonschema:"sorts as a JSON array, exactly as the Notion API's sorts (for example [{\"property\":\"Due\",\"direction\":\"ascending\"}])"`
}

// DatabaseAddRowInput is the input for the database_add_row tool.
type DatabaseAddRowInput struct {
	climcp.ProfileInput
	ID            string `json:"id" jsonschema:"database ID"`
	Title         string `json:"title,omitempty" jsonschema:"row title (put into the title property)"`
	TitleProperty string `json:"title_property,omitempty" jsonschema:"name of the database's title property (default Name)"`
	Properties    string `json:"properties,omitempty" jsonschema:"property values as a JSON object in the Notion API shape (for example {\"Status\":{\"select\":{\"name\":\"Done\"}}})"`
	Children      string `json:"children,omitempty" jsonschema:"row page body as a JSON array of Notion block objects"`
}

// DatabaseCreateInput is the input for the database_create tool.
type DatabaseCreateInput struct {
	climcp.ProfileInput
	ParentPage string `json:"parent_page" jsonschema:"ID of the page to create the database under"`
	Title      string `json:"title,omitempty" jsonschema:"database title"`
	Properties string `json:"properties,omitempty" jsonschema:"property schema as a JSON object in the Notion API shape (default: one title property named Name)"`
}

// DatabaseUpdateInput is the input for the database_update tool.
type DatabaseUpdateInput struct {
	climcp.ProfileInput
	ID          string `json:"id" jsonschema:"database ID"`
	Title       string `json:"title,omitempty" jsonschema:"new title"`
	Description string `json:"description,omitempty" jsonschema:"new description"`
	Properties  string `json:"properties,omitempty" jsonschema:"property schema changes as a JSON object. When you edit a select, multi_select or status property, put the property's current options list in full plus the new ones in options — any option left out is deleted. Setting a property to null, changing a property type and dropping an existing option are closed by default (allow-list entries database update --remove-property, --change-type, --remove-option)"`
}

func registerDatabase(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "database_get",
		Description: "Read a Notion database and its property schema (property names, types, select options) — read it before querying or adding rows." + sharedNote,
	}, bin, func(in DatabaseIDInput) (call, error) {
		id, err := need("id", in.ID)
		return call{args: []string{"database", "get"}, positional: []string{id}}, err
	})

	register(s, &mcp.Tool{
		Name:        "database_query",
		Description: "Read the rows (pages) of a Notion database with an optional filter and sorts in the Notion API's JSON shape. It is a read although the API call is a POST, so it needs no allow list." + sharedNote,
	}, bin, func(in DatabaseQueryInput) (call, error) {
		id, err := need("id", in.ID)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		if err := f.jsonFlag("filter", in.Filter, '{'); err != nil {
			return call{}, err
		}
		if err := f.jsonFlag("sorts", in.Sorts, '['); err != nil {
			return call{}, err
		}
		in.Paging.apply(&f)
		return call{args: append([]string{"database", "query"}, f...), positional: []string{id}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "database_add_row",
		Description: "Add a row (page) to a Notion database. Read the schema with database_get first so the property names and types match.",
	}, bin, func(in DatabaseAddRowInput) (call, error) {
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
		if err := f.jsonFlag("children", in.Children, '['); err != nil {
			return call{}, err
		}
		return call{args: append([]string{"database", "add-row"}, f...), positional: []string{id}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "database_create",
		Description: "Create a Notion database under a page.",
	}, bin, func(in DatabaseCreateInput) (call, error) {
		parent, err := need("parent_page", in.ParentPage)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		f.str("parent-page", parent)
		f.str("title", in.Title)
		if err := f.jsonFlag("properties", in.Properties, '{'); err != nil {
			return call{}, err
		}
		return call{args: append([]string{"database", "create"}, f...)}, nil
	})

	register(s, &mcp.Tool{
		Name:        "database_update",
		Description: "Change the title, description or property schema of a Notion database (add or rename properties, edit select options). When you edit select, multi_select or status options, send the property's current options in full plus the new ones: Notion deletes every option you leave out. Closed by default (the CLI answers not_allowed): setting a property to null (removes it and its values from every row), changing a property type and dropping an existing option run only if the person listed \"database update --remove-property\", \"database update --change-type\" or \"database update --remove-option\" under notion-cli in ~/.config/hive-cli/allow.yaml — never edit that file yourself.",
	}, bin, func(in DatabaseUpdateInput) (call, error) {
		id, err := need("id", in.ID)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		f.str("title", in.Title)
		f.str("description", in.Description)
		if err := f.jsonFlag("properties", in.Properties, '{'); err != nil {
			return call{}, err
		}
		return call{args: append([]string{"database", "update"}, f...), positional: []string{id}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "database_archive",
		Description: "Archive a Notion database (move it to the trash; database_restore brings it back)." + closedNote,
	}, bin, func(in DatabaseIDInput) (call, error) {
		id, err := need("id", in.ID)
		return call{args: []string{"database", "archive"}, positional: []string{id}}, err
	})

	register(s, &mcp.Tool{
		Name:        "database_restore",
		Description: "Restore an archived Notion database from the trash.",
	}, bin, func(in DatabaseIDInput) (call, error) {
		id, err := need("id", in.ID)
		return call{args: []string{"database", "restore"}, positional: []string{id}}, err
	})
}
