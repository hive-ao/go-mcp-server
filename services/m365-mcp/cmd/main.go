// @author Seok Kyun. Choi.
// @since 2026-12-10
package main

import (
	"context"
	"log"
	"os"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hive-ao/go-mcp-server/services/m365-mcp/internal/config"
	"github.com/hive-ao/go-mcp-server/services/m365-mcp/internal/tools"
)

func main() {
	bin, err := climcp.ResolveBinary("m365-cli", "M365_MCP_CLI_BIN")

	// `config` is the Hive configuration contract, not an MCP tool. Only
	// `config verify` and the refresh token rotation check need the CLI, so a
	// missing binary is not fatal here.
	if args := os.Args[1:]; climcp.IsConfigCommand(args) {
		path, rest := climcp.ExtractFlag(args[1:], "config")
		os.Exit(climcp.RunConfig(context.Background(), config.New(bin, path), rest, os.Stdin, os.Stdout))
	}

	if err != nil {
		log.Fatal(err)
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "m365-mcp", Version: "0.1.0"}, nil)
	tools.RegisterAll(server, bin)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
