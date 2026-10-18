// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every whitelisted slack-mcp tool on server, each
// invoking the slack-cli binary at bin. slack-cli's underlying SDK
// (go-integrations-sdk/pkg/slack) has no message-delete function, so
// message_delete is the only always-refused stub — see docs/mcp-design.md.
func RegisterAll(s *mcp.Server, bin string) {
	registerChannel(s, bin)
	registerMessage(s, bin)
	registerThread(s, bin)
	registerUser(s, bin)
	registerDM(s, bin)
	registerProfile(s, bin)
	registerDelete(s)
}
