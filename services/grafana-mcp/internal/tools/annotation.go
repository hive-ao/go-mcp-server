// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// AnnotationListInput is the input for the annotation_list tool.
type AnnotationListInput struct {
	climcp.ProfileInput
	Since string   `json:"since,omitempty" jsonschema:"relative time range as a Go duration string (default 1h); ignored when start is set"`
	Start string   `json:"start,omitempty" jsonschema:"range start, RFC3339; overrides since"`
	End   string   `json:"end,omitempty" jsonschema:"range end, RFC3339 (default now)"`
	Tags  []string `json:"tags,omitempty" jsonschema:"filter by tags"`
	Limit int      `json:"limit,omitempty" jsonschema:"max results (default 100)"`
}

// AnnotationTagsInput is the input for the annotation_tags tool.
type AnnotationTagsInput struct {
	climcp.ProfileInput
}

func registerAnnotation(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "annotation_list",
		Description: "List Grafana annotations (event markers) over a time range",
	}, bin, func(in AnnotationListInput) []string {
		args := []string{"annotation", "list"}
		args = appendStr(args, "--since", in.Since)
		args = appendStr(args, "--start", in.Start)
		args = appendStr(args, "--end", in.End)
		for _, tag := range in.Tags {
			args = append(args, "--tag", tag)
		}
		args = appendInt(args, "--limit", in.Limit)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "annotation_tags",
		Description: "List every tag used by any Grafana annotation",
	}, bin, func(in AnnotationTagsInput) []string {
		return []string{"annotation", "tags"}
	})
}
