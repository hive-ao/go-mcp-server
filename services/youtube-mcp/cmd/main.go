// @author Seok Kyun. Choi.
// @since 2026-10-09
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hive-ao/go-mcp-server/services/youtube-mcp/internal/config"
	"github.com/hive-ao/go-mcp-server/services/youtube-mcp/internal/tools"
)

func main() {
	bin, err := climcp.ResolveBinary("youtube-cli", "YOUTUBE_MCP_CLI_BIN")

	// HIVE_CLI_CONFIG (the JSON of `config apply`) is handed to youtube-cli as
	// YOUTUBE_CLI_CONFIG_DATA; nothing is written to disk.
	rt, rerr := climcp.ApplyRuntimeConfig(config.New(bin, ""), "YOUTUBE_CLI_CONFIG_DATA")
	if rerr != nil {
		fmt.Fprintln(os.Stderr, rerr)
		os.Exit(1)
	}

	// `config` is the Hive configuration contract, not an MCP tool. Only
	// `config verify` needs the CLI, so a missing binary is not fatal here.
	if args := os.Args[1:]; climcp.IsConfigCommand(args) {
		path, rest := climcp.ExtractFlag(args[1:], "config")
		os.Exit(climcp.RunConfig(context.Background(), rt.Wrap(config.New(bin, path)), rest, os.Stdin, os.Stdout))
	}

	if err != nil {
		log.Fatal(err)
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "youtube-mcp", Version: "0.1.0"}, nil)
	tools.RegisterAll(server, bin)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
