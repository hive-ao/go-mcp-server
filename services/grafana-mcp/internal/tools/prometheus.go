// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// PrometheusQueryInput is the input for the prometheus_query tool.
type PrometheusQueryInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Prometheus datasource UID"`
	Query      string `json:"query" jsonschema:"PromQL query"`
	Time       string `json:"time,omitempty" jsonschema:"instant to evaluate at, RFC3339 (default now)"`
}

// PrometheusQueryRangeInput is the input for the prometheus_query_range
// tool.
type PrometheusQueryRangeInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Prometheus datasource UID"`
	Query      string `json:"query" jsonschema:"PromQL query"`
	Since      string `json:"since,omitempty" jsonschema:"relative time range as a Go duration string (default 1h); ignored when start is set"`
	Start      string `json:"start,omitempty" jsonschema:"range start, RFC3339; overrides since"`
	End        string `json:"end,omitempty" jsonschema:"range end, RFC3339 (default now)"`
	Step       string `json:"step,omitempty" jsonschema:"query resolution as a Go duration string (default 15s) — widen it for long ranges or the point count explodes"`
}

// PrometheusMetricsInput is the input for the prometheus_metrics tool.
type PrometheusMetricsInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Prometheus datasource UID"`
}

// PrometheusLabelsInput is the input for the prometheus_labels tool.
type PrometheusLabelsInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Prometheus datasource UID"`
}

// PrometheusLabelValuesInput is the input for the prometheus_label_values
// tool.
type PrometheusLabelValuesInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Prometheus datasource UID"`
	Label      string `json:"label" jsonschema:"label name to list values for"`
}

// PrometheusMetadataInput is the input for the prometheus_metadata tool.
type PrometheusMetadataInput struct {
	climcp.ProfileInput
	Datasource string `json:"datasource" jsonschema:"Prometheus datasource UID"`
	Metric     string `json:"metric,omitempty" jsonschema:"narrow to a single metric name (default: every metric)"`
}

// PrometheusSeriesInput is the input for the prometheus_series tool.
type PrometheusSeriesInput struct {
	climcp.ProfileInput
	Datasource string   `json:"datasource" jsonschema:"Prometheus datasource UID"`
	Match      []string `json:"match" jsonschema:"one or more PromQL series selectors, e.g. up{job=\"api\"}"`
	Since      string   `json:"since,omitempty" jsonschema:"relative time range as a Go duration string (default 1h); ignored when start is set"`
	Start      string   `json:"start,omitempty" jsonschema:"range start, RFC3339; overrides since"`
	End        string   `json:"end,omitempty" jsonschema:"range end, RFC3339 (default now)"`
}

func registerPrometheus(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "prometheus_query",
		Description: "Run a PromQL instant query against a Prometheus datasource",
	}, bin, func(in PrometheusQueryInput) []string {
		args := []string{"prometheus", "query", "--datasource", in.Datasource, "--query", in.Query}
		return appendStr(args, "--time", in.Time)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "prometheus_query_range",
		Description: "Run a PromQL range query against a Prometheus datasource",
	}, bin, func(in PrometheusQueryRangeInput) []string {
		args := []string{"prometheus", "query-range", "--datasource", in.Datasource, "--query", in.Query}
		args = appendStr(args, "--since", in.Since)
		args = appendStr(args, "--start", in.Start)
		args = appendStr(args, "--end", in.End)
		args = appendStr(args, "--step", in.Step)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "prometheus_metrics",
		Description: "List every metric name known to a Prometheus datasource",
	}, bin, func(in PrometheusMetricsInput) []string {
		return []string{"prometheus", "metrics", "--datasource", in.Datasource}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "prometheus_labels",
		Description: "List label names known to a Prometheus datasource",
	}, bin, func(in PrometheusLabelsInput) []string {
		return []string{"prometheus", "labels", "--datasource", in.Datasource}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "prometheus_label_values",
		Description: "List values seen for a label on a Prometheus datasource",
	}, bin, func(in PrometheusLabelValuesInput) []string {
		return []string{"prometheus", "label-values", "--datasource", in.Datasource, in.Label}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "prometheus_metadata",
		Description: "Show metric type/help/unit metadata from a Prometheus datasource",
	}, bin, func(in PrometheusMetadataInput) []string {
		args := []string{"prometheus", "metadata", "--datasource", in.Datasource}
		return appendStr(args, "--metric", in.Metric)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "prometheus_series",
		Description: "Enumerate time series label sets matching one or more PromQL series selectors",
	}, bin, func(in PrometheusSeriesInput) []string {
		args := []string{"prometheus", "series", "--datasource", in.Datasource}
		for _, m := range in.Match {
			args = append(args, "--match", m)
		}
		args = appendStr(args, "--since", in.Since)
		args = appendStr(args, "--start", in.Start)
		args = appendStr(args, "--end", in.End)
		return args
	})
}
