// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every apple-mcp tool on server, each invoking the
// apple-cli binary at bin. apple-cli drives the macOS Mail, Notes and Calendar
// apps through osascript and reads the iCloud Drive folder; it has no account
// key — access is the Mac's own permission. It has no delete command, so the
// delete-shaped tools are always-refused stubs (see delete.go). apple-cli has
// no HTTP API, so there is no generic `api` tool.
func RegisterAll(s *mcp.Server, bin string) {
	registerMail(s, bin)
	registerNotes(s, bin)
	registerCalendar(s, bin)
	registerDrive(s, bin)
	registerPermission(s, bin)
	registerDelete(s)
}
