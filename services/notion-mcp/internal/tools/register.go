// @author Seok Kyun. Choi.
// @since 2026-12-10
// Package tools registers one MCP tool per notion-cli command. The commands
// that archive (the Notion trash) are registered like any other: whether they
// run is decided by notion-cli's allow list (~/.config/hive-cli/allow.yaml),
// and a closed command comes back as the CLI's not_allowed error. DELETE is
// not an operation of the Notion API wrapper at all, so there is nothing to
// refuse.
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every notion-mcp tool on s, each invoking the
// notion-cli binary at bin. auth login and auth logout are not tools: the
// token is configuration (config verbs, NOTION_CLI_TOKEN), not something an
// agent sets.
func RegisterAll(s *mcp.Server, bin string) {
	registerSearch(s, bin)
	registerPage(s, bin)
	registerBlock(s, bin)
	registerDatabase(s, bin)
	registerComment(s, bin)
	registerUser(s, bin)
	registerAPI(s, bin)
	registerAuth(s, bin)
	registerProfile(s)
}

// closedNote ends the description of every archive tool.
const closedNote = " Closed by default: it runs only if the person listed it in ~/.config/hive-cli/allow.yaml (the CLI answers not_allowed otherwise) — never edit that file yourself."

// sharedNote ends the description of the tools that read the workspace: the
// integration sees only what was shared with it.
const sharedNote = " Only pages and databases that were shared (connected) with the integration are visible; an object_not_found error usually means it was not shared."
