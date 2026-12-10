// @author Seok Kyun. Choi.
// @since 2026-12-10
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hive-ao/go-mcp-server/services/apple-mcp/internal/config"
	"github.com/hive-ao/go-mcp-server/services/apple-mcp/internal/tools"
)

func main() {
	bin, err := climcp.ResolveBinary("apple-cli", "APPLE_MCP_CLI_BIN")

	// apple-cli has no configuration text; HIVE_CLI_CONFIG is only validated.
	rt, rerr := climcp.ApplyRuntimeConfig(config.New(bin), "APPLE_CLI_CONFIG_DATA")
	if rerr != nil {
		fmt.Fprintln(os.Stderr, rerr)
		os.Exit(1)
	}

	// `config` is the Hive configuration contract, not an MCP tool. Only
	// `config verify` needs the CLI, so a missing binary is not fatal here.
	if args := os.Args[1:]; climcp.IsConfigCommand(args) {
		os.Exit(climcp.RunConfig(context.Background(), rt.Wrap(config.New(bin)), args[1:], os.Stdin, os.Stdout))
	}

	if err != nil {
		log.Fatal(err)
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "apple-mcp", Version: "0.1.0"}, nil)
	tools.RegisterAll(server, bin)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
