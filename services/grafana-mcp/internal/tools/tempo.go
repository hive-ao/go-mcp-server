// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TempoSearchInput is the input for the tempo_search tool.
type TempoSearchInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Tempo datasource UID"`
	Query      string `json:"query" jsonschema:"TraceQL query"`
	Since      string `json:"since,omitempty" jsonschema:"relative time range as a Go duration string (default 1h)"`
	Limit      int    `json:"limit,omitempty" jsonschema:"max traces to return (default 20)"`
}

// TempoTraceViewInput is the input for the tempo_trace_view tool.
type TempoTraceViewInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Tempo datasource UID"`
	TraceID    string `json:"trace_id" jsonschema:"trace ID"`
}

// TempoTagsInput is the input for the tempo_tags tool.
type TempoTagsInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Tempo datasource UID"`
}

// TempoTagValuesInput is the input for the tempo_tag_values tool.
type TempoTagValuesInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Tempo datasource UID"`
	Tag        string `json:"tag" jsonschema:"tag name"`
}

func registerTempo(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "tempo_search",
		Description: "Search Tempo traces by TraceQL",
	}, bin, func(in TempoSearchInput) []string {
		args := []string{"tempo", "search", "--datasource", in.Datasource, "--query", in.Query}
		args = appendStr(args, "--since", in.Since)
		args = appendInt(args, "--limit", in.Limit)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "tempo_trace_view",
		Description: "Show a single trace's full span tree (large — OpenTelemetry JSON)",
	}, bin, func(in TempoTraceViewInput) []string {
		return []string{"tempo", "trace", "view", "--datasource", in.Datasource, in.TraceID}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "tempo_tags",
		Description: "List tag names known to a Tempo datasource",
	}, bin, func(in TempoTagsInput) []string {
		return []string{"tempo", "tags", "--datasource", in.Datasource}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "tempo_tag_values",
		Description: "List values seen for a tag on a Tempo datasource",
	}, bin, func(in TempoTagValuesInput) []string {
		return []string{"tempo", "tag-values", "--datasource", in.Datasource, in.Tag}
	})
}
