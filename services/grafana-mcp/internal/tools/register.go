// @author Seok Kyun. Choi.
// @since 2026-07-19
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every whitelisted grafana-mcp tool on server, each
// invoking the grafana-cli binary at bin. grafana-cli's underlying SDK
// (go-integrations-sdk/pkg/grafana) is read-only, so there are no
// write/delete tools to register here — see docs/mcp-design.md.
func RegisterAll(s *mcp.Server, bin string) {
	registerDashboard(s, bin)
	registerFolder(s, bin)
	registerDatasource(s, bin)
	registerLoki(s, bin)
	registerPrometheus(s, bin)
	registerAlert(s, bin)
	registerAnnotation(s, bin)
	registerTempo(s, bin)
	registerProfile(s, bin)
}
