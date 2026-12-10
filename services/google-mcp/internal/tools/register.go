// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// RegisterAll registers every google-mcp tool on server, each invoking the
// google-cli binary at bin. One tool maps to one google-cli command (Gmail,
// Chat, Calendar, Drive, Keep and the generic `api` call). The commands
// google-cli blocks by default — sending mail or chat, deleting, emptying the
// trash, public/domain sharing, calendar changes that notify attendees, api
// writes — stay blocked until a person allows them in
// ~/.config/hive-cli/allow.yaml; the tool then returns google-cli's own
// refusal. google-cli has a command for every delete, so there are no
// always-refused stubs.
func RegisterAll(s *mcp.Server, bin string) {
	registerGmail(s, bin)
	registerChat(s, bin)
	registerCalendar(s, bin)
	registerDrive(s, bin)
	registerKeep(s, bin)
	registerAPI(s, bin)
}

// blocked is appended to the description of every tool whose google-cli
// command is closed by default.
const blocked = " Blocked by default — runs only when a person lists the command in ~/.config/hive-cli/allow.yaml (google-cli entry)."

// reg registers one CLI-backed tool.
func reg[In any](s *mcp.Server, bin, name, desc string, toArgs func(In) []string) {
	climcp.RegisterCLITool(s, &mcp.Tool{Name: name, Description: desc}, bin, toArgs)
}

// regFile registers a tool for a CLI command that saves its result with
// --output; the content comes back base64-encoded next to the CLI metadata.
func regFile[In any](s *mcp.Server, bin, name, desc string, toArgs func(In) []string) {
	climcp.RegisterCLIToolWithOutputFile(s, &mcp.Tool{Name: name, Description: desc}, bin, toArgs)
}
