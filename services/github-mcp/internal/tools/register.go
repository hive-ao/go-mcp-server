// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every whitelisted github-mcp tool on server, each
// invoking the github-cli binary at bin. See docs/mcp-design.md for the
// whitelist and its rationale.
func RegisterAll(s *mcp.Server, bin string) {
	registerRepo(s, bin)
	registerIssue(s, bin)
	registerPR(s, bin)
	registerLabel(s, bin)
	registerWebhook(s, bin)
	registerFile(s, bin)
	registerWorkflow(s, bin)
	registerRun(s, bin)
	registerVariable(s, bin)
	registerActions(s, bin)
	registerProfile(s, bin)
	registerRelease(s, bin)
	registerDelete(s, bin)
}
