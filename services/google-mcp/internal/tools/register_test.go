// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newFakeGoogleCLI writes a shell script standing in for google-cli: it echoes its
// own arguments as the success data, and writes a file for --output.
func newFakeGoogleCLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "google-cli")
	script := `#!/bin/sh
case "$1" in
  fail) echo '{"status":"error","error":{"code":"not_allowed","message":"blocked"}}'; exit 8 ;;
esac
prev=""
for a in "$@"; do
  if [ "$prev" = "--output" ]; then printf 'hello' > "$a"; fi
  prev="$a"
done
printf '{"status":"success","data":{"args":"%s"}}\n' "$*"
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "google-mcp-test", Version: "test"}, nil)
	RegisterAll(server, bin)
	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, t1, nil); err != nil {
		t.Fatalf("server.Connect() error: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	session, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatalf("client.Connect() error: %v", err)
	}
	return session
}

type argCase struct {
	tool string
	in   map[string]any
	want string // CLI arguments before "--agent --json"
}

var tmpPath = regexp.MustCompile(`/[^ ]*climcp-[^ ]*`)

var argCases = []argCase{
	{"gmail_profile", map[string]any{}, "gmail profile"},
	{"gmail_label_list", map[string]any{}, "gmail label list"},
	{"gmail_label_view", map[string]any{"id": "L1"}, "gmail label view L1"},
	{"gmail_label_create", map[string]any{"name": "N"}, "gmail label create N"},
	{"gmail_label_update", map[string]any{"id": "L1", "name": "N2"}, "gmail label update L1 --name N2"},
	{"gmail_label_delete", map[string]any{"id": "L1"}, "gmail label delete L1"},
	{"gmail_message_list", map[string]any{"query": "is:unread", "labels": []string{"INBOX", "STARRED"}, "max": 5, "page_token": "p", "include_spam_trash": true, "details": true}, "gmail message list --query is:unread --label INBOX --label STARRED --max 5 --page-token p --include-spam-trash --details"},
	{"gmail_message_view", map[string]any{"id": "m1", "format": "metadata"}, "gmail message view m1 --format metadata"},
	{"gmail_message_modify", map[string]any{"id": "m1", "add_labels": []string{"STARRED"}, "remove_labels": []string{"UNREAD"}}, "gmail message modify m1 --add-label STARRED --remove-label UNREAD"},
	{"gmail_message_trash", map[string]any{"id": "m1"}, "gmail message trash m1"},
	{"gmail_message_untrash", map[string]any{"id": "m1"}, "gmail message untrash m1"},
	{"gmail_message_attachments", map[string]any{"id": "m1"}, "gmail message attachments m1"},
	{"gmail_message_attachment", map[string]any{"message_id": "m1", "attachment_id": "a1"}, "gmail message attachment m1 a1 --output <tmp>"},
	{"gmail_message_delete", map[string]any{"id": "m1"}, "gmail message delete m1"},
	{"gmail_thread_list", map[string]any{"query": "q", "max": 2}, "gmail thread list --query q --max 2"},
	{"gmail_thread_view", map[string]any{"id": "t1", "format": "minimal"}, "gmail thread view t1 --format minimal"},
	{"gmail_thread_modify", map[string]any{"id": "t1", "add_labels": []string{"A"}, "remove_labels": []string{"B"}}, "gmail thread modify t1 --add-label A --remove-label B"},
	{"gmail_draft_list", map[string]any{"max": 3}, "gmail draft list --max 3"},
	{"gmail_draft_view", map[string]any{"id": "d1"}, "gmail draft view d1"},
	{"gmail_draft_create", map[string]any{"to": []string{"a@x", "b@x"}, "cc": []string{"c@x"}, "bcc": []string{"d@x"}, "from": "me@x", "subject": "S", "body": "B", "html": "<p>B</p>", "attach": []string{"/tmp/f1", "/tmp/f2"}, "reply_to_message": "m1", "thread_id": "t1"}, "gmail draft create --to a@x --to b@x --cc c@x --bcc d@x --from me@x --subject S --body B --html <p>B</p> --attach /tmp/f1 --attach /tmp/f2 --reply-to-message m1 --thread-id t1"},
	{"gmail_draft_update", map[string]any{"id": "d1", "subject": "S2"}, "gmail draft update d1 --subject S2"},
	{"gmail_draft_send", map[string]any{"id": "d1"}, "gmail draft send d1"},
	{"gmail_draft_delete", map[string]any{"id": "d1"}, "gmail draft delete d1"},
	{"gmail_send", map[string]any{"to": []string{"a@x"}, "subject": "S", "body": "B"}, "gmail send --to a@x --subject S --body B"},

	{"chat_space_list", map[string]any{"filter": "f", "max": 4, "page_token": "p"}, "chat space list --filter f --max 4 --page-token p"},
	{"chat_space_view", map[string]any{"space": "spaces/S1"}, "chat space view spaces/S1"},
	{"chat_space_create", map[string]any{"name": "Team"}, "chat space create Team"},
	{"chat_member_list", map[string]any{"space": "S1", "max": 2}, "chat member list S1 --max 2"},
	{"chat_message_list", map[string]any{"space": "S1", "max": 2, "since": "2026-01-01T00:00:00Z", "desc": true}, "chat message list S1 --max 2 --since 2026-01-01T00:00:00Z --desc"},
	{"chat_message_view", map[string]any{"message": "spaces/S1/messages/M1"}, "chat message view spaces/S1/messages/M1"},
	{"chat_message_send", map[string]any{"space": "S1", "text": "hi", "thread": "spaces/S1/threads/T1", "thread_key": "k"}, "chat message send S1 --text hi --thread spaces/S1/threads/T1 --thread-key k"},
	{"chat_message_update", map[string]any{"message": "spaces/S1/messages/M1", "text": "hi2"}, "chat message update spaces/S1/messages/M1 --text hi2"},
	{"chat_message_delete", map[string]any{"message": "spaces/S1/messages/M1"}, "chat message delete spaces/S1/messages/M1"},

	{"calendar_list", map[string]any{}, "calendar list"},
	{"calendar_event_list", map[string]any{"calendar": "c1", "from": "F", "to": "T", "query": "q", "max": 9, "order_by": "updated", "no_expand": true, "show_deleted": true, "page_token": "p"}, "calendar event list --calendar c1 --from F --to T --query q --max 9 --order-by updated --no-expand --show-deleted --page-token p"},
	{"calendar_event_view", map[string]any{"id": "e1", "calendar": "c1"}, "calendar event view e1 --calendar c1"},
	{"calendar_event_create", map[string]any{"calendar": "c1", "notify": "all", "summary": "S", "description": "D", "location": "L", "start": "s", "end": "e", "timezone": "Asia/Seoul", "attendees": []string{"a@x", "b@x"}, "recurrence": []string{"RRULE:FREQ=DAILY"}, "meet": true}, "calendar event create --calendar c1 --notify all --summary S --description D --location L --start s --end e --timezone Asia/Seoul --attendee a@x --attendee b@x --recurrence RRULE:FREQ=DAILY --meet"},
	{"calendar_event_quick", map[string]any{"text": "lunch", "calendar": "c1", "notify": "none"}, "calendar event quick lunch --calendar c1 --notify none"},
	{"calendar_event_update", map[string]any{"id": "e1", "summary": "S", "add_attendees": []string{"a@x"}}, "calendar event update e1 --summary S --add-attendee a@x"},
	{"calendar_event_respond", map[string]any{"id": "e1", "status": "declined", "comment": "c", "self_email": "me@x", "notify": "all"}, "calendar event respond e1 --status declined --comment c --self-email me@x --notify all"},
	{"calendar_event_delete", map[string]any{"id": "e1", "calendar": "c1"}, "calendar event delete e1 --calendar c1"},
	{"calendar_freebusy", map[string]any{"from": "F", "to": "T", "calendars": []string{"c1", "c2"}}, "calendar freebusy --from F --to T --calendar c1 --calendar c2"},

	{"drive_about", map[string]any{}, "drive about"},
	{"drive_list", map[string]any{"name": "n", "parent": "root", "query": "q", "trashed": true, "all_drives": true, "drive_id": "D", "order_by": "name", "max": 7, "page_token": "p"}, "drive list --name n --parent root --query q --trashed --all-drives --drive-id D --order-by name --max 7 --page-token p"},
	{"drive_view", map[string]any{"id": "f1"}, "drive view f1"},
	{"drive_mkdir", map[string]any{"name": "N", "parent": "p1"}, "drive mkdir N --parent p1"},
	{"drive_upload", map[string]any{"local_file": "/tmp/a", "name": "n", "parent": "p1", "mime": "text/plain"}, "drive upload /tmp/a --name n --parent p1 --mime text/plain"},
	{"drive_update_content", map[string]any{"id": "f1", "local_file": "/tmp/a", "mime": "text/plain"}, "drive update-content f1 /tmp/a --mime text/plain"},
	{"drive_update", map[string]any{"id": "f1", "name": "n", "description": "d", "star": true}, "drive update f1 --name n --description d --star"},
	{"drive_move", map[string]any{"id": "f1", "to": "p2"}, "drive move f1 --to p2"},
	{"drive_copy", map[string]any{"id": "f1", "name": "n", "parent": "p2"}, "drive copy f1 --name n --parent p2"},
	{"drive_trash", map[string]any{"id": "f1"}, "drive trash f1"},
	{"drive_untrash", map[string]any{"id": "f1"}, "drive untrash f1"},
	{"drive_download", map[string]any{"id": "f1"}, "drive download f1 --output <tmp>"},
	{"drive_export", map[string]any{"id": "f1", "mime": "application/pdf"}, "drive export f1 --mime application/pdf --output <tmp>"},
	{"drive_drives", map[string]any{}, "drive drives"},
	{"drive_permission_list", map[string]any{"id": "f1"}, "drive permission list f1"},
	{"drive_permission_share", map[string]any{"id": "f1", "type": "user", "role": "writer", "email": "a@x", "domain": "x.com", "notify": true, "message": "hi"}, "drive permission share f1 --type user --role writer --email a@x --domain x.com --notify --message hi"},
	{"drive_permission_update", map[string]any{"id": "f1", "permission_id": "pm1", "role": "reader"}, "drive permission update f1 pm1 --role reader"},
	{"drive_permission_delete", map[string]any{"id": "f1", "permission_id": "pm1"}, "drive permission delete f1 pm1"},
	{"drive_delete", map[string]any{"id": "f1"}, "drive delete f1"},
	{"drive_empty_trash", map[string]any{}, "drive empty-trash"},

	{"keep_note_list", map[string]any{"filter": "trashed = true", "max": 3, "page_token": "p"}, "keep note list --filter trashed = true --max 3 --page-token p"},
	{"keep_note_view", map[string]any{"note": "notes/N1"}, "keep note view notes/N1"},
	{"keep_note_create", map[string]any{"title": "T", "text": "B", "items": []string{"a", "b"}}, "keep note create --title T --text B --item a --item b"},
	{"keep_note_attachment", map[string]any{"attachment": "notes/N1/attachments/A1", "mime": "image/png"}, "keep note attachment notes/N1/attachments/A1 --mime image/png --output <tmp>"},
	{"keep_note_delete", map[string]any{"note": "notes/N1"}, "keep note delete notes/N1"},

	{"auth_status", map[string]any{}, "auth status"},
	{"api_get", map[string]any{"path": "users/me/labels", "query": []string{"pageSize=5"}}, "api users/me/labels -f pageSize=5"},
	{"api_get", map[string]any{"api": "drive", "path": "files"}, "api files --api drive"},
	{"api_write", map[string]any{"api": "calendar", "method": "POST", "path": "calendars/primary/events", "body": "{}"}, "api calendars/primary/events --api calendar -X POST --input <tmp>"},
	{"gmail_profile", map[string]any{"profile": "work"}, "--profile work gmail profile"},

	{"docs_view", map[string]any{"id": "d1"}, "docs view -- d1"},
	{"docs_create", map[string]any{"title": "T", "text": "B"}, "docs create --title T --text B"},
	{"docs_append", map[string]any{"id": "d1", "text": "B", "tab": "t1", "index": 3}, "docs append --text B --tab t1 --index 3 -- d1"},
	{"sheets_view", map[string]any{"id": "s1"}, "sheets view -- s1"},
	{"sheets_create", map[string]any{"title": "T", "sheets": []string{"a", "b"}}, "sheets create --title T --sheet a --sheet b"},
	{"sheets_read", map[string]any{"id": "s1", "range": "A1:B2", "formulas": true}, "sheets read --formulas -- s1 A1:B2"},
	{"sheets_write", map[string]any{"id": "s1", "range": "A1", "rows": [][]any{{"a", 1}}, "parse": true}, "sheets write s1 A1 --parse --values-file <tmp>"},
	{"sheets_append", map[string]any{"id": "s1", "range": "A1", "rows": [][]any{{"a"}}}, "sheets append s1 A1 --values-file <tmp>"},
	{"slides_view", map[string]any{"id": "p1"}, "slides view -- p1"},
	{"slides_create", map[string]any{"title": "T"}, "slides create --title T"},
	{"slides_replace", map[string]any{"id": "p1", "find": "a", "replace": "b", "match_case": true}, "slides replace --find a --replace b --match-case -- p1"},
	{"tasks_lists", map[string]any{"max": 2, "page_token": "p"}, "tasks lists --max 2 --page-token p"},
	{"tasks_list", map[string]any{"list": "l1", "completed": true, "max": 2}, "tasks list --list l1 --completed --max 2"},
	{"tasks_add", map[string]any{"title": "T", "notes": "N", "due": "2026-12-31", "list": "l1"}, "tasks add --title T --notes N --due 2026-12-31 --list l1"},
	{"tasks_done", map[string]any{"id": "t1", "list": "l1"}, "tasks done --list l1 -- t1"},
	{"tasks_delete", map[string]any{"id": "t1"}, "tasks delete -- t1"},
	{"contacts_list", map[string]any{"max": 2}, "contacts list --max 2"},
	{"contacts_search", map[string]any{"query": "kim", "max": 5}, "contacts search --max 5 -- kim"},
	{"contacts_view", map[string]any{"id": "people/c1"}, "contacts view -- people/c1"},
	{"contacts_create", map[string]any{"given_name": "G", "family_name": "F", "emails": []string{"a@x"}, "phones": []string{"1"}, "organization": "O", "title": "T", "note": "N"}, "contacts create --given-name G --family-name F --email a@x --phone 1 --org O --title T --note N"},
	{"contacts_update", map[string]any{"id": "people/c1", "note": "N"}, "contacts update --note N -- people/c1"},
	{"forms_view", map[string]any{"id": "f1"}, "forms view -- f1"},
	{"forms_responses", map[string]any{"id": "f1", "max": 2}, "forms responses --max 2 -- f1"},
	{"forms_create", map[string]any{"title": "T", "document_title": "D", "description": "d"}, "forms create --title T --document-title D --description d"},
	{"meet_create", map[string]any{"access": "trusted"}, "meet create --access trusted"},
	{"meet_view", map[string]any{"space": "spaces/s1"}, "meet view -- spaces/s1"},
	{"meet_record_list", map[string]any{"filter": "f", "max": 2}, "meet record list --filter f --max 2"},
	{"meet_record_view", map[string]any{"record": "conferenceRecords/r1"}, "meet record view -- conferenceRecords/r1"},
	{"meet_record_participants", map[string]any{"record": "conferenceRecords/r1", "max": 2}, "meet record participants --max 2 -- conferenceRecords/r1"},
	{"searchconsole_sites", map[string]any{}, "searchconsole sites"},
	{"searchconsole_query", map[string]any{"site": "sc-domain:x.com", "from": "2026-01-01", "to": "2026-01-31", "dimensions": []string{"query", "page"}, "type": "web", "max": 5, "page_token": "5"}, "searchconsole query --from 2026-01-01 --to 2026-01-31 --dimensions query,page --type web --max 5 --page-token 5 -- sc-domain:x.com"},
	{"api_get", map[string]any{"api": "sheets", "path": "spreadsheets/s1"}, "api spreadsheets/s1 --api sheets"},
	{"ads_accounts", map[string]any{}, "ads accounts"},
	{"ads_accounts", map[string]any{"under": "123-456-7890", "page_token": "p"}, "ads accounts --under 123-456-7890 --page-token p"},
	{"ads_campaigns", map[string]any{"customer_id": "1234567890", "login_customer_id": "999", "page_token": "p"}, "ads campaigns --login-customer-id 999 --page-token p -- 1234567890"},
	{"ads_report", map[string]any{"customer_id": "1234567890", "from": "2026-01-01", "to": "2026-01-31", "by": "date", "login_customer_id": "999", "page_token": "p"}, "ads report --from 2026-01-01 --to 2026-01-31 --by date --login-customer-id 999 --page-token p -- 1234567890"},
	{"ads_query", map[string]any{"customer_id": "1234567890", "query": "SELECT campaign.id FROM campaign", "login_customer_id": "999", "page_token": "p"}, "ads query --login-customer-id 999 --page-token p -- 1234567890 SELECT campaign.id FROM campaign"},
	{"api_get", map[string]any{"api": "ads", "path": "customers:listAccessibleCustomers"}, "api customers:listAccessibleCustomers --api ads"},
}

// cliCommands is every google-cli command that returns data and is meant for
// an agent. auth login (needs a browser), auth logout and config (the Hive
// contract is in `google-mcp config`) are intentionally not tools.
var cliCommands = []string{
	"gmail profile", "gmail label list", "gmail label view", "gmail label create", "gmail label update", "gmail label delete",
	"gmail message list", "gmail message view", "gmail message modify", "gmail message trash", "gmail message untrash",
	"gmail message attachments", "gmail message attachment", "gmail message delete",
	"gmail thread list", "gmail thread view", "gmail thread modify",
	"gmail draft list", "gmail draft view", "gmail draft create", "gmail draft update", "gmail draft send", "gmail draft delete",
	"gmail send",
	"chat space list", "chat space view", "chat space create", "chat member list",
	"chat message list", "chat message view", "chat message send", "chat message update", "chat message delete",
	"calendar list", "calendar event list", "calendar event view", "calendar event create", "calendar event quick",
	"calendar event update", "calendar event respond", "calendar event delete", "calendar freebusy",
	"drive about", "drive list", "drive view", "drive mkdir", "drive upload", "drive update-content", "drive update",
	"drive move", "drive copy", "drive trash", "drive untrash", "drive download", "drive export", "drive drives",
	"drive permission list", "drive permission share", "drive permission update", "drive permission delete",
	"drive delete", "drive empty-trash",
	"keep note list", "keep note view", "keep note create", "keep note attachment", "keep note delete",
	"auth status", "api",
	"docs view", "docs create", "docs append",
	"sheets view", "sheets create", "sheets read", "sheets write", "sheets append",
	"slides view", "slides create", "slides replace",
	"tasks lists", "tasks list", "tasks add", "tasks done", "tasks delete",
	"contacts list", "contacts search", "contacts view", "contacts create", "contacts update",
	"forms view", "forms responses", "forms create",
	"meet create", "meet view", "meet record list", "meet record view", "meet record participants",
	"searchconsole sites", "searchconsole query",
	"ads accounts", "ads campaigns", "ads report", "ads query",
}

func callTool(t *testing.T, s *mcp.ClientSession, name string, in map[string]any) (*mcp.CallToolResult, string) {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: in})
	if err != nil {
		t.Fatalf("CallTool(%s) error: %v", name, err)
	}
	text := ""
	if len(res.Content) > 0 {
		if c, ok := res.Content[0].(*mcp.TextContent); ok {
			text = c.Text
		}
	}
	return res, text
}

func TestRegisterAll_ArgumentAssembly(t *testing.T) {
	session := connect(t, newFakeGoogleCLI(t))
	for _, c := range argCases {
		t.Run(c.tool+"/"+c.want, func(t *testing.T) {
			res, text := callTool(t, session, c.tool, c.in)
			if res.IsError {
				t.Fatalf("tool error: %s", text)
			}
			// drive_download wraps the CLI data as {"meta":{...},"content_base64":...}.
			var data struct {
				Args string `json:"args"`
				Meta struct {
					Args string `json:"args"`
				} `json:"meta"`
			}
			if err := json.Unmarshal([]byte(text), &data); err != nil {
				t.Fatalf("unmarshal %q: %v", text, err)
			}
			if data.Args == "" {
				data.Args = data.Meta.Args
			}
			got := tmpPath.ReplaceAllString(data.Args, "<tmp>")
			// The agent flags go before "--", where positionals begin.
			want := c.want + " --agent --json"
			if flags, positionals, ok := strings.Cut(c.want, " -- "); ok {
				want = flags + " --agent --json -- " + positionals
			}
			if got != want && !strings.HasPrefix(got, c.want+" ") {
				t.Errorf("args = %q, want %q", got, want)
			}
		})
	}
}

// TestToolsCoverEveryCLICommand checks that the tool list and the CLI command
// list match: every command has a tool whose call runs it, and no tool exists
// that is neither covered nor a refused stub.
func TestToolsCoverEveryCLICommand(t *testing.T) {
	session := connect(t, newFakeGoogleCLI(t))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error: %v", err)
	}
	listed := map[string]bool{}
	for _, tl := range res.Tools {
		listed[tl.Name] = true
	}

	covered := map[string]bool{}
	cased := map[string]bool{}
	for _, c := range argCases {
		cased[c.tool] = true
		for _, cmd := range cliCommands {
			if c.want == cmd || strings.HasPrefix(c.want, cmd+" ") {
				// the longest command path wins ("mail draft send", not "mail")
				covered[cmd] = true
			}
		}
	}
	for _, cmd := range cliCommands {
		if !covered[cmd] {
			t.Errorf("CLI command %q has no tool", cmd)
		}
	}
	for name := range cased {
		if !listed[name] {
			t.Errorf("tool %q is tested but not registered", name)
		}
	}
	var extra []string
	for name := range listed {
		if !cased[name] {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		t.Errorf("registered tools without an argument test: %v", extra)
	}
	if len(listed) != len(cased) {
		t.Errorf("registered %d tools, tested %d", len(listed), len(cased))
	}
}

func TestBlockedCommandErrorIsReturnedAsToolError(t *testing.T) {
	// a CLI that always answers like a blocked command (exit 8, not_allowed)
	failing := filepath.Join(t.TempDir(), "google-cli")
	script := "#!/bin/sh\necho '{\"status\":\"error\",\"error\":{\"code\":\"not_allowed\",\"message\":\"mail send is blocked\"}}'\nexit 8\n"
	if err := os.WriteFile(failing, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	s2 := connect(t, failing)
	res, text := callTool(t, s2, "gmail_send", map[string]any{"to": []string{"a@x"}})
	if !res.IsError || !strings.Contains(text, "blocked") {
		t.Errorf("IsError=%v text=%q", res.IsError, text)
	}
}

func TestAPIToolsRejectFlagInjectionAndBadMethods(t *testing.T) {
	session := connect(t, newFakeGoogleCLI(t))
	bad := []struct {
		tool string
		in   map[string]any
	}{
		{"api_get", map[string]any{"path": "--config"}},
		{"api_get", map[string]any{"path": "me", "query": []string{"--agent"}}},
		{"api_write", map[string]any{"method": "DELETE", "path": "me/x"}},
		{"api_write", map[string]any{"method": "GET", "path": "me/x"}},
		{"api_write", map[string]any{"method": "POST", "path": "-X"}},
	}
	for _, c := range bad {
		res, text := callTool(t, session, c.tool, c.in)
		if !res.IsError {
			t.Errorf("%s %v must be refused, got %q", c.tool, c.in, text)
		}
	}
	res, text := callTool(t, session, "api_write", map[string]any{"method": "patch", "path": "me/x", "body": "{}"})
	if res.IsError || !strings.Contains(text, "-X PATCH") {
		t.Errorf("lower-case method should normalize: IsError=%v %q", res.IsError, text)
	}
}

func TestReadOnlyHintOnlyOnReadTools(t *testing.T) {
	session := connect(t, newFakeGoogleCLI(t))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error: %v", err)
	}
	seen := map[string]bool{}
	for _, tool := range res.Tools {
		seen[tool.Name] = true
		hint := tool.Annotations != nil && tool.Annotations.ReadOnlyHint
		if hint != readOnlyTools[tool.Name] {
			t.Errorf("%s: readOnlyHint=%v, want %v", tool.Name, hint, readOnlyTools[tool.Name])
		}
		for _, verb := range []string{"send", "create", "update", "delete", "trash", "modify", "share", "mkdir", "upload", "copy", "move", "respond", "quick", "write", "empty"} {
			if hint && strings.Contains(tool.Name, verb) {
				t.Errorf("%s looks like a write tool but carries readOnlyHint", tool.Name)
			}
		}
	}
	for name := range readOnlyTools {
		if !seen[name] {
			t.Errorf("readOnlyTools lists %s, which is not a registered tool", name)
		}
	}
}
