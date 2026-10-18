// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every whitelisted ga4-mcp tool on server, each
// invoking the ga4-cli binary at bin. ga4-cli's underlying SDK
// (go-integrations-sdk/pkg/ga4) is read-only, so no refused stubs exist.
func RegisterAll(s *mcp.Server, bin string) {
	registerProperty(s, bin)
	registerReport(s, bin)
	registerProfile(s, bin)
}
