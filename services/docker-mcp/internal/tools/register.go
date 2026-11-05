// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package tools registers docker-mcp's tools, one per docker-cli subcommand.
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// closedNote marks a tool whose docker-cli command is irreversible. docker-cli
// keeps it closed unless a person put the command path in
// ~/.config/hive-cli/allow.yaml (go-platform-cli pkg/guard); a closed call
// comes back as docker-cli's not_allowed error. This server never reads or
// bypasses the file.
const closedNote = " — closed by default: runs only if a person allowed it in ~/.config/hive-cli/allow.yaml (never edit that file yourself; relay the refusal to the user)"

// RegisterAll registers every docker-mcp tool on s, each invoking the
// docker-cli binary at bin.
func RegisterAll(s *mcp.Server, bin string) {
	registerRead(s, bin)
	registerWrite(s, bin)
	registerCompose(s, bin)
	registerGuarded(s, bin)
}
