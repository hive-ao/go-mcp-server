// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every whitelisted gitlab-mcp tool on server, each
// invoking the gitlab-cli binary at bin. See docs/mcp-design.md for the
// whitelist and the rationale for not auto-mirroring the full CLI surface.
func RegisterAll(s *mcp.Server, bin string) {
	registerMR(s, bin)
	registerPipeline(s, bin)
	registerSchedule(s, bin)
	registerComment(s, bin)
	registerDiscussion(s, bin)
	registerProfile(s, bin)
	registerProject(s, bin)
	registerTrigger(s, bin)
	registerVariable(s, bin)
	registerGroup(s, bin)
	registerFile(s, bin)
	registerIssue(s, bin)
	registerLabel(s, bin)
	registerMilestone(s, bin)
	registerSearch(s, bin)
	registerTimeTrack(s, bin, "mr")
	registerTimeTrack(s, bin, "issue")
	registerEvents(s, bin, "mr")
	registerEvents(s, bin, "issue")
	registerCommit(s, bin)
	registerRelease(s, bin)
	registerDelete(s, bin)
}
