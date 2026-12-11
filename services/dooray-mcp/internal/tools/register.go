// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every whitelisted dooray-mcp tool on server, each
// invoking the dooray-cli binary at bin. See docs/mcp-design.md for the
// whitelist and the rationale for not auto-mirroring the full CLI surface.
func RegisterAll(s *mcp.Server, bin string) {
	registerProject(s, bin)
	registerPost(s, bin)
	registerPostComment(s, bin)
	registerWiki(s, bin)
	registerWikiComment(s, bin)
	registerMessenger(s, bin)
	registerMember(s, bin)
	registerTag(s, bin)
	registerWorkflow(s, bin)
	registerMilestone(s, bin)
	registerDrive(s, bin)
	registerProfile(s, bin)
	registerDelete(s)
}

// readOnly marks tools that leave nothing behind outside the call (lists,
// lookups, searches). MCP hosts may let them run without asking; tools that
// send, create, change or delete never carry it.
var readOnly = &mcp.ToolAnnotations{ReadOnlyHint: true}
