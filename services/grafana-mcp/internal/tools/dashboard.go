// @author Seok Kyun. Choi.
// @since 2026-07-19
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DashboardListInput is the input for the dashboard_list tool.
type DashboardListInput struct {
	climcp.ProfileInput
	Query string `json:"query,omitempty" jsonschema:"search dashboards by title/tag; omit for all dashboards visible to the token"`
}

// DashboardViewInput is the input for the dashboard_view tool.
type DashboardViewInput struct {
	climcp.ProfileInput
	UID string `json:"uid" jsonschema:"dashboard UID"`
}

func registerDashboard(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "dashboard_list",
		Description: "Search Grafana dashboards by title/tag",
	}, bin, func(in DashboardListInput) []string {
		args := []string{"dashboard", "list"}
		args = appendStr(args, "--query", in.Query)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "dashboard_view",
		Description: "Show a Grafana dashboard's full model (panels, targets, template variables) by UID",
	}, bin, func(in DashboardViewInput) []string {
		return []string{"dashboard", "view", in.UID}
	})
}
