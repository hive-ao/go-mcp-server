// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ReportRunInput is the input for the report_run tool.
type ReportRunInput struct {
	climcp.ProfileInput
	Property   string   `json:"property,omitempty" jsonschema:"GA4 property ID; omit for the default property"`
	Metrics    []string `json:"metrics" jsonschema:"metric API names, e.g. sessions, activeUsers"`
	Dimensions []string `json:"dimensions,omitempty" jsonschema:"dimension API names, e.g. country, eventName"`
	Start      string   `json:"start,omitempty" jsonschema:"start date: YYYY-MM-DD, today, yesterday, or NdaysAgo (default 7daysAgo)"`
	End        string   `json:"end,omitempty" jsonschema:"end date, same syntax as start (default today)"`
	Filters    []string `json:"filters,omitempty" jsonschema:"AND-ed dimension filters: dim==value, dim=~substring, dim=^prefix"`
	OrderBy    []string `json:"order_by,omitempty" jsonschema:"metric or dimension name, optionally suffixed :desc"`
	Limit      int      `json:"limit,omitempty" jsonschema:"max rows (default 100, max 1000); the result reports row_count and truncated"`
}

// ReportRealtimeInput is the input for the realtime_report tool.
type ReportRealtimeInput struct {
	climcp.ProfileInput
	Property   string   `json:"property,omitempty" jsonschema:"GA4 property ID; omit for the default property"`
	Metrics    []string `json:"metrics" jsonschema:"realtime metric API names, e.g. activeUsers"`
	Dimensions []string `json:"dimensions,omitempty" jsonschema:"realtime dimension API names, e.g. country"`
	Minutes    int      `json:"minutes,omitempty" jsonschema:"look-back window in minutes (default 30)"`
	Limit      int      `json:"limit,omitempty" jsonschema:"max rows (default 100, max 1000)"`
}

// CompatibilityInput is the input for the compatibility_check tool.
type CompatibilityInput struct {
	climcp.ProfileInput
	Property   string   `json:"property,omitempty" jsonschema:"GA4 property ID; omit for the default property"`
	Metrics    []string `json:"metrics" jsonschema:"metric API names"`
	Dimensions []string `json:"dimensions" jsonschema:"dimension API names"`
}

// appendList appends flag with the comma-joined values, skipping empty lists.
func appendList(args []string, flag string, values []string) []string {
	if len(values) == 0 {
		return args
	}
	return append(args, flag, strings.Join(values, ","))
}

func registerReport(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "report_run",
		Description: "Run a GA4 core report (sessions, users, events, conversions by dimension over a date range). " +
			"Check names with metadata and unsure combinations with compatibility_check first. " +
			"Result rows are capped by Limit; row_count is the full row count and truncated tells if rows were cut.",
	}, bin, func(in ReportRunInput) []string {
		args := []string{"report", "run"}
		args = appendStr(args, "--property", in.Property)
		args = appendList(args, "--metrics", in.Metrics)
		args = appendList(args, "--dimensions", in.Dimensions)
		args = appendStr(args, "--start", in.Start)
		args = appendStr(args, "--end", in.End)
		for _, f := range in.Filters {
			args = append(args, "--filter", f)
		}
		args = appendList(args, "--order-by", in.OrderBy)
		args = appendInt(args, "--limit", in.Limit)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "realtime_report",
		Description: "Run a GA4 realtime report (activity in the last Minutes minutes, default 30)",
	}, bin, func(in ReportRealtimeInput) []string {
		args := []string{"report", "realtime"}
		args = appendStr(args, "--property", in.Property)
		args = appendList(args, "--metrics", in.Metrics)
		args = appendList(args, "--dimensions", in.Dimensions)
		args = appendInt(args, "--minutes", in.Minutes)
		args = appendInt(args, "--limit", in.Limit)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "compatibility_check",
		Description: "Check whether a set of dimensions and metrics can be combined in one report, before calling report_run",
	}, bin, func(in CompatibilityInput) []string {
		args := []string{"report", "compatibility"}
		args = appendStr(args, "--property", in.Property)
		args = appendList(args, "--metrics", in.Metrics)
		args = appendList(args, "--dimensions", in.Dimensions)
		return args
	})
}
