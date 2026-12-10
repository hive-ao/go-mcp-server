// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newFakeCLI writes a shell script standing in for apple-cli: it appends its
// arguments to <script>.args and answers with a success envelope.
func newFakeCLI(t *testing.T) (bin, argsFile string) {
	t.Helper()
	bin = filepath.Join(t.TempDir(), "apple-cli")
	script := "#!/bin/sh\necho \"$@\" >> \"$0.args\"\necho '{\"status\":\"success\",\"data\":[]}'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, bin + ".args"
}

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "apple-mcp-test", Version: "test"}, nil)
	RegisterAll(server, bin)
	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, t1, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil).Connect(ctx, t2, nil)
	if err != nil {
		t.Fatal(err)
	}
	return session
}

// cliCommands lists every leaf command of apple-cli (go-platform-cli cli/apple)
// with the tool that must cover it, the arguments that call it and the argv the
// CLI must receive. Adding a CLI command without a row here fails the
// coverage check below only if a tool is also missing, so keep it in step with
// `apple-cli --help`.
var cliCommands = []struct {
	tool string
	args map[string]any
	argv string
}{
	{"mail_mailboxes", map[string]any{}, "mail mailboxes"},
	{"mail_list", map[string]any{"account": "iCloud", "mailbox": "INBOX", "limit": 5, "unread": true}, "mail list --account iCloud --mailbox INBOX --limit 5 --unread"},
	{"mail_get", map[string]any{"id": "42", "account": "iCloud"}, "mail get 42 --account iCloud"},
	{"mail_send", map[string]any{"to": []string{"a@x.com", "b@x.com"}, "cc": []string{"c@x.com"}, "subject": "hi", "body": "text"}, "mail send --to a@x.com --to b@x.com --cc c@x.com --subject hi --body text"},
	{"notes_folders", map[string]any{}, "notes folders"},
	{"notes_list", map[string]any{"folder": "Work", "limit": 3}, "notes list --folder Work --limit 3"},
	{"notes_get", map[string]any{"id": "n1"}, "notes get n1"},
	{"notes_create", map[string]any{"title": "T", "folder": "Work", "body": "B"}, "notes create --title T --folder Work --body B"},
	{"notes_append", map[string]any{"id": "n1", "text": "more"}, "notes append n1 --text more"},
	{"calendar_list", map[string]any{}, "calendar list"},
	{"calendar_events_list", map[string]any{"calendar": "Home", "from": "2026-12-10", "to": "2026-12-11", "limit": 9}, "calendar events list --calendar Home --from 2026-12-10 --to 2026-12-11 --limit 9"},
	{"calendar_events_create", map[string]any{"calendar": "Home", "title": "Lunch", "start": "2026-12-10T12:00:00+09:00", "end": "2026-12-10T13:00:00+09:00", "location": "Cafe", "notes": "n", "all_day": false}, "calendar events create --calendar Home --title Lunch --start 2026-12-10T12:00:00+09:00 --end 2026-12-10T13:00:00+09:00 --location Cafe --notes n"},
	{"drive_ls", map[string]any{"path": "Docs"}, "drive ls Docs"},
	{"drive_get", map[string]any{"drive_path": "Docs/a.txt", "local_path": "/tmp/a.txt", "force": true}, "drive get Docs/a.txt /tmp/a.txt --force"},
	{"drive_put", map[string]any{"local_path": "/tmp/a.txt", "drive_path": "Docs/a.txt"}, "drive put /tmp/a.txt Docs/a.txt"},
	{"permission_status", map[string]any{}, "auth status"},
}

var refusedTools = []string{"mail_delete", "notes_delete", "calendar_events_delete", "drive_delete"}

func TestRegisterAll_ToolListMatchesCLICommands(t *testing.T) {
	bin, _ := newFakeCLI(t)
	session := connect(t, bin)

	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, tool := range res.Tools {
		got = append(got, tool.Name)
	}
	want := append([]string{}, refusedTools...)
	for _, c := range cliCommands {
		want = append(want, c.tool)
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("tools = %v\nwant    %v", got, want)
	}
}

func TestRegisterAll_EachToolCallsItsCLICommand(t *testing.T) {
	for _, c := range cliCommands {
		t.Run(c.tool, func(t *testing.T) {
			bin, argsFile := newFakeCLI(t)
			session := connect(t, bin)
			result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: c.tool, Arguments: c.args})
			if err != nil {
				t.Fatal(err)
			}
			if result.IsError {
				t.Fatalf("tool error: %+v", result.Content)
			}
			raw, err := os.ReadFile(argsFile)
			if err != nil {
				t.Fatal(err)
			}
			want := c.argv + " --agent --json"
			if got := strings.TrimSpace(string(raw)); got != want {
				t.Errorf("argv = %q, want %q", got, want)
			}
		})
	}
}

func TestRegisterAll_DeleteToolsAlwaysRefuseWithoutTouchingCLI(t *testing.T) {
	bin, argsFile := newFakeCLI(t)
	session := connect(t, bin)
	for _, name := range refusedTools {
		result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: map[string]any{"id": "1", "calendar": "c", "title": "t", "path": "p"}})
		if err != nil {
			t.Fatal(err)
		}
		if !result.IsError {
			t.Errorf("%s: IsError = false", name)
		}
	}
	if _, err := os.Stat(argsFile); err == nil {
		t.Error("a refused tool invoked the CLI")
	}
}

func TestRegisterAll_CLIFailureSurfacesAsToolError(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "apple-cli")
	script := "#!/bin/sh\necho '{\"status\":\"error\",\"error\":{\"code\":\"not_allowed\",\"message\":\"mail send는 허용 목록에 없다\"}}'\nexit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	session := connect(t, bin)
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "mail_send", Arguments: map[string]any{"to": []string{"a@x.com"}, "subject": "s"}})
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError {
		t.Fatal("IsError = false, want true when the CLI refuses")
	}
}
