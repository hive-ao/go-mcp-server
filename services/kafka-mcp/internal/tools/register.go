// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every whitelisted kafka-mcp tool on server, each
// invoking the kafka-cli binary at bin. kafka-cli's underlying SDK
// (go-integrations-sdk/pkg/kafka) is read-only, so there is only one
// always-refused stub (topic_delete) — see docs/mcp-design.md.
func RegisterAll(s *mcp.Server, bin string) {
	registerCluster(s, bin)
	registerTopic(s, bin)
	registerGroup(s, bin)
	registerMessage(s, bin)
	registerProfile(s, bin)
	registerDelete(s)
}
