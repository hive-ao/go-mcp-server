// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every whitelisted quality-mcp tool on server, each
// invoking the quality-cli binary at bin. quality-cli only reads existing
// coverage reports, so no write or refused tools exist.
func RegisterAll(s *mcp.Server, bin string) {
	registerCoverage(s, bin)
}
