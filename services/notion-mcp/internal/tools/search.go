// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// SearchInput is the input for the search tool.
type SearchInput struct {
	climcp.ProfileInput
	Paging
	Query string `json:"query,omitempty" jsonschema:"text to find in page and database titles; omit to list everything shared with the integration"`
	Type  string `json:"type,omitempty" jsonschema:"restrict to page or database (default both)"`
	Sort  string `json:"sort,omitempty" jsonschema:"order by last edited time: ascending or descending"`
}

func registerSearch(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "search",
		Description: "Search the pages and databases shared with the integration by title (Notion search is a title search, not full text)." + sharedNote,
	}, bin, func(in SearchInput) (call, error) {
		f := flags{}
		f.str("type", in.Type)
		f.str("sort", in.Sort)
		in.Paging.apply(&f)
		c := call{args: append([]string{"search"}, f...)}
		if q := strings.TrimSpace(in.Query); q != "" {
			c.positional = []string{q}
		}
		return c, nil
	})
}
