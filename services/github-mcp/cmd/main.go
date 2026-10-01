// @author Seok Kyun. Choi.
// @since 2026-07-13
package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"

	"github.com/hive-ao/go-mcp-server/services/github-mcp/internal/tools"
)

func main() {
	bin, err := climcp.ResolveBinary("github-cli", "GITHUB_MCP_CLI_BIN")
	if err != nil {
		log.Fatal(err)
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "github-mcp", Version: "0.1.0"}, nil)
	tools.RegisterAll(server, bin)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
