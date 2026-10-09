// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every whitelisted youtube-mcp tool on server, each
// invoking the youtube-cli binary at bin. Write tools (upload, update,
// playlist, reply, caption) never delete; delete-shaped tools are refused
// stubs. youtube-cli's `auth login` needs a browser and is not exposed.
func RegisterAll(s *mcp.Server, bin string) {
	registerChannel(s, bin)
	registerVideo(s, bin)
	registerPlaylist(s, bin)
	registerEngagement(s, bin)
	registerAnalytics(s, bin)
	registerDelete(s)
}
