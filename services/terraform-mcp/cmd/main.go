// Command terraform-mcp exposes terraform-cli as an MCP server over stdio.
package main

import (
	"context"
	"log"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hive-ao/go-mcp-server/services/terraform-mcp/internal/tools"
)

func main() {
	bin, err := climcp.ResolveBinary("terraform-cli", "TERRAFORM_MCP_CLI_BIN")
	if err != nil {
		log.Fatal(err)
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "terraform-mcp", Version: "0.1.0"}, nil)
	tools.RegisterAll(server, bin)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
