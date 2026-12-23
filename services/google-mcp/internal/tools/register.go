// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// RegisterAll registers every google-mcp tool on server, each invoking the
// google-cli binary at bin. One tool maps to one google-cli command (Gmail,
// Chat, Calendar, Drive, Keep, Docs, Sheets, Slides, Tasks, Contacts, Forms,
// Meet, Search Console, Ads and the generic `api` call). The commands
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
	registerDocs(s, bin)
	registerSheets(s, bin)
	registerSlides(s, bin)
	registerTasks(s, bin)
	registerContacts(s, bin)
	registerForms(s, bin)
	registerMeet(s, bin)
	registerSearchConsole(s, bin)
	registerAds(s, bin)
	registerAPI(s, bin)
}

// blocked is appended to the description of every tool whose google-cli
// command is closed by default.
const blocked = " Blocked by default — runs only when a person lists the command in ~/.config/hive-cli/allow.yaml (google-cli entry)."

// reg registers one CLI-backed tool.
func reg[In any](s *mcp.Server, bin, name, desc string, toArgs func(In) []string) {
	climcp.RegisterCLITool(s, &mcp.Tool{Name: name, Description: desc, Annotations: annotationsFor(name)}, bin, toArgs)
}

// regFile registers a tool for a CLI command that saves its result with
// --output; the content comes back base64-encoded next to the CLI metadata.
func regFile[In any](s *mcp.Server, bin, name, desc string, toArgs func(In) []string) {
	climcp.RegisterCLIToolWithOutputFile(s, &mcp.Tool{Name: name, Description: desc, Annotations: annotationsFor(name)}, bin, toArgs)
}

// readOnlyTools are the tools that leave nothing behind in the account (lists,
// views, searches, downloads into the call result). MCP hosts may let them run
// without asking. A tool that is unclear is left out, so it is treated as a
// write.
var readOnlyTools = map[string]bool{
	"auth_status": true, "api_get": true,
	"chat_space_list": true, "chat_space_view": true, "chat_member_list": true,
	"chat_message_list": true, "chat_message_view": true,
	"calendar_list": true, "calendar_event_list": true, "calendar_event_view": true, "calendar_freebusy": true,
	"drive_about": true, "drive_list": true, "drive_view": true, "drive_drives": true,
	"drive_permission_list": true, "drive_download": true, "drive_export": true,
	"gmail_profile": true, "gmail_label_list": true, "gmail_label_view": true,
	"gmail_message_list": true, "gmail_message_view": true, "gmail_message_attachments": true, "gmail_message_attachment": true,
	"gmail_thread_list": true, "gmail_thread_view": true, "gmail_draft_list": true, "gmail_draft_view": true,
	"keep_note_list": true, "keep_note_view": true, "keep_note_attachment": true,
	"docs_view": true, "sheets_view": true, "sheets_read": true, "slides_view": true,
	"tasks_lists": true, "tasks_list": true,
	"contacts_list": true, "contacts_search": true, "contacts_view": true,
	"forms_view": true, "forms_responses": true,
	"meet_view": true, "meet_record_list": true, "meet_record_view": true, "meet_record_participants": true,
	"searchconsole_sites": true, "searchconsole_query": true,
	"ads_accounts": true, "ads_campaigns": true, "ads_report": true, "ads_query": true,
}

var readOnlyAnnotations = &mcp.ToolAnnotations{ReadOnlyHint: true}

// annotationsFor returns the read-only annotation for a read tool, nil otherwise.
func annotationsFor(name string) *mcp.ToolAnnotations {
	if readOnlyTools[name] {
		return readOnlyAnnotations
	}
	return nil
}
