// @author Seok Kyun. Choi.
// @since 2026-10-10
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every whitelisted sonarqube-mcp tool on server, each
// invoking the sonar-cli binary at bin. sonar-cli is read-only, so no refused
// stubs exist. Typical flow: quality_gate_status -> issue_list / coverage_files
// -> uncovered_lines -> fix locally -> rule_view for how to fix a rule.
func RegisterAll(s *mcp.Server, bin string) {
	registerProject(s, bin)
	registerQuality(s, bin)
	registerCoverage(s, bin)
}
