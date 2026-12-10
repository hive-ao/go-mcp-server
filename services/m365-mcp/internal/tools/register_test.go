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

// newFakeM365CLI writes a shell script standing in for m365-cli: it echoes its
// own arguments as the success data, and writes a file for --output.
func newFakeM365CLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "m365-cli")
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
	server := mcp.NewServer(&mcp.Implementation{Name: "m365-mcp-test", Version: "test"}, nil)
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
	{"mail_folders", map[string]any{}, "mail folders"},
	{"mail_folders", map[string]any{"limit": 5}, "mail folders --limit 5"},
	{"mail_folder_create", map[string]any{"name": "A", "parent": "inbox"}, "mail folder create A --parent inbox"},
	{"mail_list", map[string]any{"folder": "inbox", "search": "x", "filter": "f", "unread": true, "limit": 3}, "mail list --folder inbox --search x --filter f --unread --limit 3"},
	{"mail_view", map[string]any{"id": "m1"}, "mail view m1"},
	{"mail_attachments", map[string]any{"id": "m1"}, "mail attachments m1"},
	{"mail_draft_create", map[string]any{"to": []string{"a@x", "b@x"}, "cc": []string{"c@x"}, "subject": "S", "body": "B", "html": true, "importance": "high"}, "mail draft create --to a@x --to b@x --cc c@x --subject S --body B --html --importance high"},
	{"mail_draft_update", map[string]any{"id": "d1", "subject": "S2"}, "mail draft update d1 --subject S2"},
	{"mail_draft_send", map[string]any{"id": "d1"}, "mail draft send d1"},
	{"mail_reply", map[string]any{"id": "m1", "all": true, "comment": "ok"}, "mail reply m1 --all --comment ok"},
	{"mail_send", map[string]any{"to": []string{"a@x"}, "subject": "S", "body": "B", "no_save_sent": true}, "mail send --to a@x --subject S --body B --no-save-sent"},
	{"mail_mark", map[string]any{"id": "m1", "read": true}, "mail mark m1 --read"},
	{"mail_move", map[string]any{"id": "m1", "to": "archive"}, "mail move m1 --to archive"},

	{"calendar_list", map[string]any{}, "calendar list"},
	{"calendar_events", map[string]any{"calendar": "c1", "from": "2026-01-01T00:00:00Z", "to": "2026-02-01T00:00:00Z", "limit": 9}, "calendar events --calendar c1 --from 2026-01-01T00:00:00Z --to 2026-02-01T00:00:00Z --limit 9"},
	{"calendar_event_view", map[string]any{"id": "e1"}, "calendar event view e1"},
	{"calendar_event_create", map[string]any{"subject": "S", "start": "s", "end": "e", "attendees": []string{"a@x", "b@x"}, "online": true, "all_day": true, "location": "L", "body": "B", "html": true, "calendar": "c1"}, "calendar event create --subject S --start s --end e --body B --html --location L --attendee a@x --attendee b@x --online --all-day --calendar c1"},
	{"calendar_event_update", map[string]any{"id": "e1", "subject": "S", "start": "s", "end": "e", "body": "B", "location": "L"}, "calendar event update e1 --subject S --start s --end e --body B --location L"},
	{"calendar_event_respond", map[string]any{"id": "e1", "accept": true, "comment": "c", "no_notify": true}, "calendar event respond e1 --accept --comment c --no-notify"},

	{"todo_lists", map[string]any{}, "todo lists"},
	{"todo_list_create", map[string]any{"name": "N"}, "todo list create N"},
	{"todo_list_rename", map[string]any{"list_id": "l1", "name": "N"}, "todo list rename l1 N"},
	{"todo_tasks", map[string]any{"list_id": "l1", "status": "completed", "limit": 2}, "todo tasks l1 --status completed --limit 2"},
	{"todo_task_view", map[string]any{"list_id": "l1", "task_id": "t1"}, "todo task view l1 t1"},
	{"todo_task_create", map[string]any{"list_id": "l1", "title": "T", "body": "B", "due": "2026-12-31", "importance": "low"}, "todo task create l1 --title T --body B --due 2026-12-31 --importance low"},
	{"todo_task_update", map[string]any{"list_id": "l1", "task_id": "t1", "title": "T", "status": "inProgress"}, "todo task update l1 t1 --title T --status inProgress"},
	{"todo_task_done", map[string]any{"list_id": "l1", "task_id": "t1"}, "todo task done l1 t1"},
	{"todo_task_reopen", map[string]any{"list_id": "l1", "task_id": "t1"}, "todo task reopen l1 t1"},

	{"drive_info", map[string]any{}, "drive info"},
	{"drive_ls", map[string]any{}, "drive ls"},
	{"drive_ls", map[string]any{"path": "/Docs", "limit": 4}, "drive ls /Docs --limit 4"},
	{"drive_view", map[string]any{"item": "/a.txt"}, "drive view /a.txt"},
	{"drive_search", map[string]any{"query": "q", "limit": 3}, "drive search q --limit 3"},
	{"drive_mkdir", map[string]any{"parent": "/", "name": "N"}, "drive mkdir / N"},
	{"drive_upload", map[string]any{"local_file": "/tmp/a", "dest": "/a", "overwrite": true}, "drive upload /tmp/a /a --overwrite"},
	{"drive_download", map[string]any{"item": "/a.txt"}, "drive download /a.txt --output <tmp>"},
	{"drive_move", map[string]any{"item": "/a", "name": "b", "to": "/d"}, "drive move /a --name b --to /d"},
	{"drive_share", map[string]any{"item": "/a", "type": "edit", "scope": "anonymous"}, "drive share /a --type edit --scope anonymous"},
	{"drive_permissions", map[string]any{"item": "/a"}, "drive permissions /a"},

	{"onenote_notebooks", map[string]any{}, "onenote notebooks"},
	{"onenote_notebook_create", map[string]any{"name": "N"}, "onenote notebook create N"},
	{"onenote_sections", map[string]any{"notebook": "n1", "limit": 2}, "onenote sections --notebook n1 --limit 2"},
	{"onenote_section_create", map[string]any{"notebook_id": "n1", "name": "S"}, "onenote section create n1 S"},
	{"onenote_pages", map[string]any{"section": "s1"}, "onenote pages --section s1"},
	{"onenote_page_view", map[string]any{"id": "p1"}, "onenote page view p1"},
	{"onenote_page_create", map[string]any{"section_id": "s1", "title": "T", "body": "B", "html": true}, "onenote page create s1 --title T --body B --html"},
	{"onenote_page_append", map[string]any{"id": "p1", "body": "B"}, "onenote page append p1 --body B"},

	{"auth_status", map[string]any{}, "auth status"},
	{"api_get", map[string]any{"path": "me/messages", "query": []string{"$top=5"}}, "api me/messages -f $top=5"},
	{"api_write", map[string]any{"method": "POST", "path": "me/events", "body": "{}"}, "api me/events -X POST --input <tmp>"},
}

// cliCommands is every m365-cli command that returns data and is meant for an
// agent. auth login (needs a browser), auth logout, auth export (prints the
// refresh token) and config (the Hive contract is in `m365-mcp config`) are
// intentionally not tools.
var cliCommands = []string{
	"mail folders", "mail folder create", "mail list", "mail view", "mail attachments",
	"mail draft create", "mail draft update", "mail draft send", "mail reply", "mail send", "mail mark", "mail move",
	"calendar list", "calendar events", "calendar event view", "calendar event create", "calendar event update", "calendar event respond",
	"todo lists", "todo list create", "todo list rename", "todo tasks",
	"todo task view", "todo task create", "todo task update", "todo task done", "todo task reopen",
	"drive info", "drive ls", "drive view", "drive search", "drive mkdir", "drive upload", "drive download",
	"drive move", "drive share", "drive permissions",
	"onenote notebooks", "onenote notebook create", "onenote sections", "onenote section create",
	"onenote pages", "onenote page view", "onenote page create", "onenote page append",
	"auth status", "api",
}

var refusedTools = []string{"mail_delete", "calendar_event_delete", "todo_task_delete", "drive_delete", "onenote_delete"}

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
	session := connect(t, newFakeM365CLI(t))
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
			if got != c.want+" --agent --json" && !strings.HasPrefix(got, c.want+" ") {
				t.Errorf("args = %q, want %q", got, c.want+" --agent --json")
			}
		})
	}
}

// TestToolsCoverEveryCLICommand checks that the tool list and the CLI command
// list match: every command has a tool whose call runs it, and no tool exists
// that is neither covered nor a refused stub.
func TestToolsCoverEveryCLICommand(t *testing.T) {
	session := connect(t, newFakeM365CLI(t))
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
		if cased[name] {
			continue
		}
		refused := false
		for _, r := range refusedTools {
			refused = refused || r == name
		}
		if !refused {
			extra = append(extra, name)
		}
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		t.Errorf("registered tools without an argument test: %v", extra)
	}
	for _, r := range refusedTools {
		if !listed[r] {
			t.Errorf("refused stub %q is not registered", r)
		}
	}
	if want := len(cased) + len(refusedTools); len(listed) != want {
		t.Errorf("registered %d tools, want %d", len(listed), want)
	}
}

func TestRefusedToolsNeverCallTheCLI(t *testing.T) {
	bin := newFakeM365CLI(t)
	session := connect(t, bin)
	for _, name := range refusedTools {
		res, text := callTool(t, session, name, map[string]any{"id": "x"})
		if !res.IsError || !strings.Contains(text, "지원하지 않습니다") {
			t.Errorf("%s: IsError=%v text=%q", name, res.IsError, text)
		}
	}
}

func TestBlockedCommandErrorIsReturnedAsToolError(t *testing.T) {
	// a CLI that always answers like a blocked command (exit 8, not_allowed)
	failing := filepath.Join(t.TempDir(), "m365-cli")
	script := "#!/bin/sh\necho '{\"status\":\"error\",\"error\":{\"code\":\"not_allowed\",\"message\":\"mail send is blocked\"}}'\nexit 8\n"
	if err := os.WriteFile(failing, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	s2 := connect(t, failing)
	res, text := callTool(t, s2, "mail_send", map[string]any{"to": []string{"a@x"}})
	if !res.IsError || !strings.Contains(text, "blocked") {
		t.Errorf("IsError=%v text=%q", res.IsError, text)
	}
}

func TestAPIToolsRejectFlagInjectionAndBadMethods(t *testing.T) {
	session := connect(t, newFakeM365CLI(t))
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
