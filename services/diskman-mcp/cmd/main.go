// Command diskman-mcp exposes diskman (disk/memory usage) as an MCP server
// over stdio.
package main

import (
	"context"
	"log"
	"os"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hive-ao/go-mcp-server/services/diskman-mcp/internal/config"
	"github.com/hive-ao/go-mcp-server/services/diskman-mcp/internal/tools"
)

func main() {
	bin, err := climcp.ResolveBinary("diskman", "DISKMAN_MCP_CLI_BIN")

	// `config` is the Hive configuration contract, not an MCP tool. diskman is
	// needed only to validate and verify, so a missing binary is not fatal here.
	if args := os.Args[1:]; climcp.IsConfigCommand(args) {
		dir, rest := climcp.ExtractFlag(args[1:], "config-dir")
		os.Exit(climcp.RunConfig(context.Background(), config.New(bin, dir), rest, os.Stdin, os.Stdout))
	}

	if err != nil {
		log.Fatal(err)
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "diskman-mcp", Version: "0.1.0"}, nil)
	tools.RegisterAll(server, bin)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
