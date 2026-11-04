// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every whitelisted git-mcp tool on server, each
// invoking the git-cli binary at bin. See docs/mcp-design.md for the
// whitelist and the rationale for not exposing an arbitrary pass-through
// tool.
func RegisterAll(s *mcp.Server, bin string) {
	registerRepo(s, bin)
	registerClone(s, bin)
	registerDelete(s, bin)
}
