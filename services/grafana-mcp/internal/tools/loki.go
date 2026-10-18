// @author Seok Kyun. Choi.
// @since 2026-07-19
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// LokiQueryRangeInput is the input for the loki_query_range tool.
type LokiQueryRangeInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Loki datasource UID"`
	Query      string `json:"query" jsonschema:"LogQL query"`
	Since      string `json:"since,omitempty" jsonschema:"relative time range as a Go duration string (default 1h); ignored when start is set"`
	Start      string `json:"start,omitempty" jsonschema:"range start, RFC3339; overrides since"`
	End        string `json:"end,omitempty" jsonschema:"range end, RFC3339 (default now)"`
	Limit      int    `json:"limit,omitempty" jsonschema:"max log lines to return (default 100)"`
}

// LokiQueryInput is the input for the loki_query tool.
type LokiQueryInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Loki datasource UID"`
	Query      string `json:"query" jsonschema:"LogQL query"`
	Time       string `json:"time,omitempty" jsonschema:"instant to query at, RFC3339 (default now)"`
	Limit      int    `json:"limit,omitempty" jsonschema:"max log lines to return (default 100)"`
}

// LokiLabelsInput is the input for the loki_labels tool.
type LokiLabelsInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Loki datasource UID"`
}

// LokiLabelValuesInput is the input for the loki_label_values tool.
type LokiLabelValuesInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Loki datasource UID"`
	Label      string `json:"label" jsonschema:"label name to list values for"`
}

func registerLoki(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "loki_query_range",
		Description: "Query Loki logs over a time range via LogQL, merged and sorted chronologically across streams",
	}, bin, func(in LokiQueryRangeInput) []string {
		args := []string{"loki", "query-range", "--datasource", in.Datasource, "--query", in.Query}
		args = appendStr(args, "--since", in.Since)
		args = appendStr(args, "--start", in.Start)
		args = appendStr(args, "--end", in.End)
		args = appendInt(args, "--limit", in.Limit)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "loki_query",
		Description: "Query Loki logs at an instant via LogQL, merged and sorted chronologically across streams",
	}, bin, func(in LokiQueryInput) []string {
		args := []string{"loki", "query", "--datasource", in.Datasource, "--query", in.Query}
		args = appendStr(args, "--time", in.Time)
		args = appendInt(args, "--limit", in.Limit)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "loki_labels",
		Description: "List Loki label names for a datasource",
	}, bin, func(in LokiLabelsInput) []string {
		return []string{"loki", "labels", "--datasource", in.Datasource}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "loki_label_values",
		Description: "List values for a Loki label on a datasource",
	}, bin, func(in LokiLabelValuesInput) []string {
		return []string{"loki", "label-values", "--datasource", in.Datasource, in.Label}
	})
}
