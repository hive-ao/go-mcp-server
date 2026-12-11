// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// WikiListInput is the input for the wiki_list tool.
type WikiListInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"Dooray project code"`
	Parent  string `json:"parent,omitempty" jsonschema:"parent page ID; omit to list top-level pages"`
}

// WikiGetInput is the input for the wiki_get tool.
type WikiGetInput struct {
	climcp.ProfileInput
	PageID string `json:"page_id" jsonschema:"wiki page ID"`
}

// WikiCreateInput is the input for the wiki_create tool.
type WikiCreateInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"Dooray project code"`
	Parent  string `json:"parent,omitempty" jsonschema:"parent page ID; omit to create at the wiki root"`
	Subject string `json:"subject" jsonschema:"page title"`
	Body    string `json:"body" jsonschema:"page content (markdown)"`
}

// WikiUpdateInput is the input for the wiki_update tool.
type WikiUpdateInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"Dooray project code"`
	PageID  string `json:"page_id" jsonschema:"wiki page ID to update"`
	Subject string `json:"subject" jsonschema:"new page title"`
	Body    string `json:"body" jsonschema:"new page content (markdown)"`
}

func registerWiki(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "wiki_list",
		Annotations: readOnly,
		Description: "List Dooray wiki pages at a given level (siblings under the same parent)",
	}, bin, func(in WikiListInput) []string {
		args := []string{"wiki", "list", "--project", in.Project}
		return appendStr(args, "--parent", in.Parent)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "wiki_get",
		Annotations: readOnly,
		Description: "Show a Dooray wiki page's details",
	}, bin, func(in WikiGetInput) []string {
		return []string{"wiki", "get", in.PageID}
	})

	climcp.RegisterCLIToolWithTempFile(s, &mcp.Tool{
		Name:        "wiki_create",
		Description: "Create a new Dooray wiki page",
	}, bin, func(in WikiCreateInput) []string {
		args := []string{"wiki", "create", "--project", in.Project, "--subject", in.Subject}
		return appendStr(args, "--parent", in.Parent)
	}, func(in WikiCreateInput) string {
		return in.Body
	})

	climcp.RegisterCLIToolWithTempFile(s, &mcp.Tool{
		Name:        "wiki_update",
		Description: "Update an existing Dooray wiki page's subject and body",
	}, bin, func(in WikiUpdateInput) []string {
		return []string{"wiki", "update", "--project", in.Project, "--id", in.PageID, "--subject", in.Subject}
	}, func(in WikiUpdateInput) string {
		return in.Body
	})
}
