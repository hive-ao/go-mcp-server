// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

func registerCluster(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "cluster_info",
		Description: "Show the Kafka cluster's broker list, controller node, and topic count",
	}, bin, func(in struct{}) []string {
		return []string{"cluster", "info"}
	})
}
