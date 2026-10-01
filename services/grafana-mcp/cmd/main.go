// @author Seok Kyun. Choi.
// @since 2026-07-19
package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"

	"github.com/hive-ao/go-mcp-server/services/grafana-mcp/internal/tools"
)

func main() {
	bin, err := climcp.ResolveBinary("grafana-cli", "GRAFANA_MCP_CLI_BIN")
	if err != nil {
		log.Fatal(err)
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "grafana-mcp", Version: "0.1.0"}, nil)
	tools.RegisterAll(server, bin)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
