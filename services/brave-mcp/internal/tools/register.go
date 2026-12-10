// @author Seok Kyun. Choi.
// @since 2026-12-10
// Package tools registers one MCP tool per brave-cli command. The Brave Search
// API is read-only, so no tool needs a refusal stub; the one closed path, the
// api command's POST, PUT and PATCH, is decided by brave-cli's allow list.
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every brave-mcp tool on s, each invoking the
// brave-cli binary at bin. auth login and auth logout are not tools: the
// token is configuration (config verbs, BRAVE_CLI_TOKEN), not something an
// agent sets.
func RegisterAll(s *mcp.Server, bin string) {
	registerSearch(s, bin)
	registerExtra(s, bin)
	registerAPI(s, bin)
	registerAuth(s, bin)
}
