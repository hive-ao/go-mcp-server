// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// AnalyticsReportInput is the input for the analytics_report tool.
type AnalyticsReportInput struct {
	Metrics    []string `json:"metrics" jsonschema:"YouTube Analytics metric names, e.g. views, estimatedMinutesWatched, averageViewDuration, subscribersGained, likes"`
	Dimensions []string `json:"dimensions,omitempty" jsonschema:"dimension names, e.g. day, video, country, deviceType, insightTrafficSourceType"`
	Start      string   `json:"start,omitempty" jsonschema:"start date YYYY-MM-DD"`
	End        string   `json:"end,omitempty" jsonschema:"end date YYYY-MM-DD"`
	Video      string   `json:"video,omitempty" jsonschema:"restrict to this video ID"`
	Filters    string   `json:"filters,omitempty" jsonschema:"Analytics filters, e.g. country==KR"`
	Sort       string   `json:"sort,omitempty" jsonschema:"sort column; prefix - for descending, e.g. -views"`
	Limit      int      `json:"limit,omitempty" jsonschema:"max rows (default 100, max 1000)"`
	Profile    string   `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

func registerAnalytics(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "analytics_report",
		Description: "Run a YouTube Analytics report (reports.query) for the channel: views, watch time, average view duration, subscriber change, likes, " +
			"broken down by day, video, country, device or traffic source. Metric and dimension names are the Analytics API's own. Uses a separate quota from the Data API.",
	}, bin, func(in AnalyticsReportInput) []string {
		args := []string{"analytics", "report", "--metrics", strings.Join(in.Metrics, ",")}
		args = appendStr(args, "--dimensions", strings.Join(in.Dimensions, ","))
		args = appendStr(args, "--start", in.Start)
		args = appendStr(args, "--end", in.End)
		args = appendStr(args, "--video", in.Video)
		args = appendStr(args, "--filters", in.Filters)
		args = appendStr(args, "--sort", in.Sort)
		args = appendInt(args, "--limit", in.Limit)
		return appendStr(args, "--profile", in.Profile)
	})
}
