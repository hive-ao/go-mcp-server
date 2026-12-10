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

// newFakeCLI writes a shell script standing in for telegram-cli: it appends its
// arguments to <script>.args and answers with a success envelope.
func newFakeCLI(t *testing.T) (bin, argsFile string) {
	t.Helper()
	bin = filepath.Join(t.TempDir(), "telegram-cli")
	script := "#!/bin/sh\necho \"$@\" >> \"$0.args\"\necho '{\"status\":\"success\",\"data\":{}}'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, bin + ".args"
}

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "telegram-mcp-test", Version: "test"}, nil)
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

// cliCommands lists every leaf command of telegram-cli (go-platform-cli
// cli/telegram) that is exposed as a tool, the arguments that call it and the
// argv the CLI must receive. Commands without a tool are in notTools.
var cliCommands = []struct {
	tool string
	args map[string]any
	argv string
}{
	{"bot_me", map[string]any{}, "bot me"},
	{"bot_send", map[string]any{"chat": "-1001234", "text": "hi", "parse_mode": "HTML", "reply_to": 5, "thread": 7, "silent": true, "no_preview": true, "protect": true, "reply_markup": "{}"}, "bot send --parse-mode HTML --reply-to 5 --thread 7 --silent --no-preview --protect --reply-markup {} --agent --json -- -1001234 hi"},
	{"bot_send_file", map[string]any{"chat": "@ch", "file": "/tmp/a.png", "kind": "photo", "caption": "c", "parse_mode": "HTML", "silent": true, "reply_to": 3}, "bot send-file --kind photo --caption c --parse-mode HTML --silent --reply-to 3 --agent --json -- @ch /tmp/a.png"},
	{"bot_edit", map[string]any{"chat": "-5", "message_id": 9, "text": "new", "parse_mode": "HTML"}, "bot edit --parse-mode HTML --agent --json -- -5 9 new"},
	{"bot_forward", map[string]any{"to_chat": "-1", "from_chat": "-2", "message_id": 4, "silent": true}, "bot forward --silent --agent --json -- -1 -2 4"},
	{"bot_action", map[string]any{"chat": "-1", "action": "typing"}, "bot action --agent --json -- -1 typing"},
	{"bot_pin", map[string]any{"chat": "-1", "message_id": 4, "silent": true}, "bot pin --silent --agent --json -- -1 4"},
	{"bot_unpin", map[string]any{"chat": "-1", "message_id": 4}, "bot unpin --agent --json -- -1 4"},
	{"bot_delete", map[string]any{"chat": "-1", "message_id": 4}, "bot delete --agent --json -- -1 4"},
	{"bot_updates", map[string]any{"offset": 10, "limit": 5, "timeout": 3, "allowed": []string{"message", "callback_query"}}, "bot updates --offset 10 --limit 5 --timeout 3 --allowed message,callback_query --agent --json"},
	{"bot_webhook_set", map[string]any{"url": "https://x/h", "secret_token": "s", "max_connections": 10, "allowed": []string{"message"}, "drop_pending": true}, "bot webhook set --secret-token s --max-connections 10 --allowed message --drop-pending --agent --json -- https://x/h"},
	{"bot_webhook_info", map[string]any{}, "bot webhook info"},
	{"bot_chat_info", map[string]any{"chat": "-100", "full": true}, "bot chat info --full --agent --json -- -100"},
	{"bot_chat_members_count", map[string]any{"chat": "-100"}, "bot chat members-count --agent --json -- -100"},
	{"bot_chat_admins", map[string]any{"chat": "-100"}, "bot chat admins --agent --json -- -100"},
	{"bot_chat_member", map[string]any{"chat": "-100", "user_id": 77}, "bot chat member --agent --json -- -100 77"},
	{"bot_file_info", map[string]any{"file_id": "F1"}, "bot file info --agent --json -- F1"},
	{"bot_file_download", map[string]any{"file_id": "F1", "out": "/tmp/f"}, "bot file download --out /tmp/f --agent --json -- F1"},
	{"user_me", map[string]any{}, "user me"},
	{"user_dialogs", map[string]any{"limit": 5}, "user dialogs --limit 5"},
	{"user_history", map[string]any{"peer": "-100123", "limit": 5, "before": 8}, "user history --limit 5 --before 8 --agent --json -- -100123"},
	{"user_send", map[string]any{"peer": "@bob", "text": "yo", "reply_to": 2, "silent": true, "no_preview": true}, "user send --reply-to 2 --silent --no-preview --agent --json -- @bob yo"},
	{"user_search", map[string]any{"query": "deploy", "in": "@bob", "limit": 5}, "user search --in @bob --limit 5 --agent --json -- deploy"},
	{"user_contacts", map[string]any{}, "user contacts"},
	{"user_resolve", map[string]any{"peer": "+8210"}, "user resolve --agent --json -- +8210"},
	{"api", map[string]any{"method": "getChat", "fields": []string{"chat_id=@x", "a=b"}}, "api --field chat_id=@x --field a=b --agent --json -- getChat"},
	{"auth_status", map[string]any{}, "auth status"},
	{"auth_logout", map[string]any{}, "auth logout"},
	{"profile_list", map[string]any{}, "config profile list"},
}

// notTools are leaf commands of telegram-cli with no tool on purpose.
var notTools = []string{
	"auth login",  // interactive (phone, code, 2FA password): a person runs it once
	"config init", // writes secrets; the Hive `config` contract owns it
}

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
	want := []string{}
	for _, c := range cliCommands {
		want = append(want, c.tool)
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("tools = %v\nwant    %v", got, want)
	}
	if len(notTools) != 2 {
		t.Errorf("notTools changed: %v", notTools)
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
			want := c.argv
			if !strings.Contains(want, "--agent --json") {
				want += " --agent --json"
			}
			if got := strings.TrimSpace(string(raw)); got != want {
				t.Errorf("argv = %q, want %q", got, want)
			}
		})
	}
}

func TestRegisterAll_ProfileIsPassedFirst(t *testing.T) {
	bin, argsFile := newFakeCLI(t)
	session := connect(t, bin)
	if _, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "bot_send", Arguments: map[string]any{"profile": "work", "chat": "-9", "text": "x"}}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(argsFile)
	want := "--profile work bot send --agent --json -- -9 x"
	if got := strings.TrimSpace(string(raw)); got != want {
		t.Errorf("argv = %q, want %q", got, want)
	}
}

func TestRegisterAll_CLIRefusalSurfacesAsToolError(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "telegram-cli")
	script := "#!/bin/sh\necho '{\"status\":\"error\",\"error\":{\"code\":\"not_allowed\",\"message\":\"bot delete는 허용 목록에 없다\"}}'\nexit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	session := connect(t, bin)
	for _, name := range []string{"bot_delete", "auth_logout"} {
		result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: map[string]any{"chat": "1", "message_id": 1}})
		if err != nil {
			t.Fatal(err)
		}
		if !result.IsError {
			t.Errorf("%s: IsError = false, want true when the CLI refuses", name)
		}
	}
}
