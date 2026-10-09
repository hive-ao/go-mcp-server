// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every whitelisted cloudflare-mcp tool on server, each
// invoking the cloudflare-cli binary at bin. The only write tool is
// dns_record_create (add-only); dns_record_delete is a refused stub.
func RegisterAll(s *mcp.Server, bin string) {
	registerZone(s, bin)
	registerDNS(s, bin)
	registerWorkers(s, bin)
	registerDelete(s)
}
