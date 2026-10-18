// @author Seok Kyun. Choi.
// @since 2026-07-19
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DatasourceViewInput is the input for the datasource_view tool.
type DatasourceViewInput struct {
	climcp.ProfileInput
	UID string `json:"uid" jsonschema:"datasource UID"`
}

// DatasourceListInput is the input for the datasource_list tool.
type DatasourceListInput struct {
	climcp.ProfileInput
}

func registerDatasource(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "datasource_list",
		Description: "List Grafana datasources",
	}, bin, func(in DatasourceListInput) []string {
		return []string{"datasource", "list"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "datasource_view",
		Description: "Show a Grafana datasource's details by UID (credentials are never included — the Grafana API excludes secureJsonData from the response)",
	}, bin, func(in DatasourceViewInput) []string {
		return []string{"datasource", "view", in.UID}
	})
}
