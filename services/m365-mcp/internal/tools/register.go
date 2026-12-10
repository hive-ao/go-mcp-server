// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every m365-mcp tool on server, each invoking the
// m365-cli binary at bin. One tool maps to one m365-cli command; the commands
// m365-cli blocks by default (sending mail, invitations, replies, sharing
// links, overwrites, api writes) stay blocked until a person allows them in
// ~/.config/hive-cli/allow.yaml. There is no delete command, so the delete
// tools are always-refused stubs.
func RegisterAll(s *mcp.Server, bin string) {
	registerMail(s, bin)
	registerCalendar(s, bin)
	registerTodo(s, bin)
	registerDrive(s, bin)
	registerOneNote(s, bin)
	registerAPI(s, bin)
	registerDelete(s)
}
