// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// fakeCLI stands in for notion-cli. It records its arguments (one per line) in
// $ARGV_FILE and the --input file in $BODY_FILE, then answers by $FAKE_MODE:
// "notallowed" and "auth" fail on standard error like the real CLI, anything
// else succeeds on standard output.
const fakeCLI = `#!/bin/sh
printf '%s\n' "$@" > "$ARGV_FILE"
for a in "$@"; do
  case "$a" in
    --input=*) cp "${a#--input=}" "$BODY_FILE" ;;
  esac
done
case "$FAKE_MODE" in
  notallowed)
    echo '{"status":"error","error":{"code":"not_allowed","message":"notion-cli page archive는 되돌릴 수 없는 작업이라 기본으로 막혀 있습니다"}}' >&2
    exit 7 ;;
  auth)
    echo '{"status":"error","error":{"code":"auth","message":"프로필에 토큰이 없습니다"}}' >&2
    exit 2 ;;
  garbage)
    echo 'not json'
    exit 1 ;;
  nullgate)
    # like notion-cli: a null property needs the allow-list entry (ALLOW_NULL=1 stands for it)
    for a in "$@"; do
      case "$a" in
        --properties=*null*)
          if [ "$ALLOW_NULL" != "1" ]; then
            echo '{"status":"error","error":{"code":"not_allowed","message":"notion-cli database update --remove-property는 기본으로 막혀 있습니다"}}' >&2
            exit 7
          fi
          printf '%s' "${a#--properties=}" > "$SENT_FILE" ;;
      esac
    done ;;
esac
echo '{"status":"success","data":{"ok":true}}'
`

// cliCommands maps every leaf command of notion-cli to the tool that covers it.
// An empty tool means the command is deliberately not a tool (see notTools).
var cliCommands = map[string]string{
	"search":           "search",
	"page get":         "page_get",
	"page create":      "page_create",
	"page update":      "page_update",
	"page property":    "page_property",
	"page archive":     "page_archive",
	"page restore":     "page_restore",
	"block get":        "block_get",
	"block children":   "block_children",
	"block append":     "block_append",
	"block update":     "block_update",
	"block archive":    "block_archive",
	"block restore":    "block_restore",
	"database get":     "database_get",
	"database query":   "database_query",
	"database add-row": "database_add_row",
	"database create":  "database_create",
	"database update":  "database_update",
	"database archive": "database_archive",
	"database restore": "database_restore",
	"comment list":     "comment_list",
	"comment create":   "comment_create",
	"user list":        "user_list",
	"user get":         "user_get",
	"user me":          "user_me",
	"api":              "api",
	"auth status":      "auth_status",
	"auth login":       "",
	"auth logout":      "",
}

// extraTools are tools with no notion-cli command behind them.
var extraTools = []string{"profile_list"}

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "notion-mcp-test", Version: "test"}, nil)
	RegisterAll(server, bin)
	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, t1, nil); err != nil {
		t.Fatalf("server.Connect: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	session, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

type harness struct {
	session  *mcp.ClientSession
	argvFile string
	bodyFile string
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "notion-cli")
	if err := os.WriteFile(bin, []byte(fakeCLI), 0o755); err != nil {
		t.Fatal(err)
	}
	h := &harness{argvFile: filepath.Join(dir, "argv"), bodyFile: filepath.Join(dir, "body")}
	t.Setenv("ARGV_FILE", h.argvFile)
	t.Setenv("BODY_FILE", h.bodyFile)
	t.Setenv("FAKE_MODE", "")
	h.session = connect(t, bin)
	return h
}

func (h *harness) call(t *testing.T, tool string, in map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := h.session.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: in})
	if err != nil {
		t.Fatalf("CallTool(%s): %v", tool, err)
	}
	return res
}

func text(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if len(res.Content) == 0 {
		t.Fatal("result has no content")
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content[0] type = %T, want *mcp.TextContent", res.Content[0])
	}
	return tc.Text
}

// argv returns the arguments the fake CLI saw in the last call.
func (h *harness) argv(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(h.argvFile)
	if err != nil {
		t.Fatalf("the CLI was not run: %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

func TestRegisterAll_CoversEveryCLICommand(t *testing.T) {
	h := newHarness(t)
	list, err := h.session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, tool := range list.Tools {
		got = append(got, tool.Name)
	}
	sort.Strings(got)

	var want []string
	for _, tool := range cliCommands {
		if tool != "" {
			want = append(want, tool)
		}
	}
	want = append(want, extraTools...)
	sort.Strings(want)

	if !reflect.DeepEqual(got, want) {
		t.Errorf("registered tools differ from the CLI command list\n got: %v\nwant: %v", got, want)
	}
}

func TestToolDescriptions_ArchiveToolsSayTheyAreClosed(t *testing.T) {
	h := newHarness(t)
	list, err := h.session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, tool := range list.Tools {
		if strings.HasSuffix(tool.Name, "_archive") {
			seen++
			if !strings.Contains(tool.Description, "allow.yaml") {
				t.Errorf("%s: description does not mention the allow list: %q", tool.Name, tool.Description)
			}
		}
	}
	if seen != 3 {
		t.Errorf("archive tools = %d, want 3 (page, block, database)", seen)
	}
}

func TestTools_ArgAssembly(t *testing.T) {
	h := newHarness(t)
	tail := []string{"--agent", "--json"}
	with := func(parts ...[]string) []string {
		var out []string
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	cases := []struct {
		name string
		tool string
		in   map[string]any
		want []string
	}{
		{"search with no input lists everything", "search", map[string]any{},
			with([]string{"search"}, tail)},
		{"search passes every filter and keeps a dash-led query positional", "search",
			map[string]any{"query": "-draft", "type": "page", "sort": "descending", "limit": 5, "all": true, "cursor": "c1"},
			with([]string{"search", "--type=page", "--sort=descending", "--limit=5", "--all", "--cursor=c1"}, tail, []string{"--", "-draft"})},
		{"profile goes first", "page_get", map[string]any{"profile": "work", "id": "abc"},
			with([]string{"--profile=work", "page", "get"}, tail, []string{"--", "abc"})},
		{"page_create under a page", "page_create",
			map[string]any{"parent_page": "p1", "title": "T", "title_property": "title", "properties": `{"A":1}`, "children": `[]`},
			with([]string{"page", "create", "--parent-page=p1", "--title=T", "--title-property=title", `--properties={"A":1}`, "--children=[]"}, tail)},
		{"page_create as a database row", "page_create",
			map[string]any{"parent_database": "d1", "title": "Row"},
			with([]string{"page", "create", "--parent-database=d1", "--title=Row"}, tail)},
		{"page_update", "page_update", map[string]any{"id": "abc", "title": "New", "properties": `{"S":{}}`},
			with([]string{"page", "update", "--title=New", `--properties={"S":{}}`}, tail, []string{"--", "abc"})},
		{"page_property", "page_property", map[string]any{"id": "abc", "property_id": "p%3Ad", "limit": 3, "cursor": "c"},
			with([]string{"page", "property", "--limit=3", "--cursor=c"}, tail, []string{"--", "abc", "p%3Ad"})},
		{"page_archive", "page_archive", map[string]any{"id": "abc"},
			with([]string{"page", "archive"}, tail, []string{"--", "abc"})},
		{"page_restore", "page_restore", map[string]any{"id": "abc"},
			with([]string{"page", "restore"}, tail, []string{"--", "abc"})},
		{"block_get", "block_get", map[string]any{"id": "b1"},
			with([]string{"block", "get"}, tail, []string{"--", "b1"})},
		{"block_children pages through", "block_children", map[string]any{"id": "b1", "all": true, "limit": 50},
			with([]string{"block", "children", "--limit=50", "--all"}, tail, []string{"--", "b1"})},
		{"block_append paragraphs", "block_append", map[string]any{"id": "b1", "text": []string{"one", "two"}, "after": "b0"},
			with([]string{"block", "append", "--text=one", "--text=two", "--after=b0"}, tail, []string{"--", "b1"})},
		{"block_append blocks", "block_append", map[string]any{"id": "b1", "children": `[{"object":"block"}]`},
			with([]string{"block", "append", `--children=[{"object":"block"}]`}, tail, []string{"--", "b1"})},
		{"block_update text", "block_update", map[string]any{"id": "b1", "text": "hi", "type": "heading_1"},
			with([]string{"block", "update", "--text=hi", "--type=heading_1"}, tail, []string{"--", "b1"})},
		{"block_update content", "block_update", map[string]any{"id": "b1", "content": `{"paragraph":{}}`},
			with([]string{"block", "update", `--content={"paragraph":{}}`}, tail, []string{"--", "b1"})},
		{"block_archive", "block_archive", map[string]any{"id": "b1"},
			with([]string{"block", "archive"}, tail, []string{"--", "b1"})},
		{"block_restore", "block_restore", map[string]any{"id": "b1"},
			with([]string{"block", "restore"}, tail, []string{"--", "b1"})},
		{"database_get", "database_get", map[string]any{"id": "d1"},
			with([]string{"database", "get"}, tail, []string{"--", "d1"})},
		{"database_query", "database_query",
			map[string]any{"id": "d1", "filter": `{"property":"S"}`, "sorts": `[{"property":"D"}]`, "limit": 10, "cursor": "c"},
			with([]string{"database", "query", `--filter={"property":"S"}`, `--sorts=[{"property":"D"}]`, "--limit=10", "--cursor=c"}, tail, []string{"--", "d1"})},
		{"database_add_row", "database_add_row",
			map[string]any{"id": "d1", "title": "R", "title_property": "Task", "properties": `{"S":{}}`, "children": `[]`},
			with([]string{"database", "add-row", "--title=R", "--title-property=Task", `--properties={"S":{}}`, "--children=[]"}, tail, []string{"--", "d1"})},
		{"database_create", "database_create", map[string]any{"parent_page": "p1", "title": "DB", "properties": `{"Name":{"title":{}}}`},
			with([]string{"database", "create", "--parent-page=p1", "--title=DB", `--properties={"Name":{"title":{}}}`}, tail)},
		{"database_update", "database_update", map[string]any{"id": "d1", "title": "X", "description": "Y", "properties": `{"New":{"rich_text":{}}}`},
			with([]string{"database", "update", "--title=X", "--description=Y", `--properties={"New":{"rich_text":{}}}`}, tail, []string{"--", "d1"})},
		{"database_archive", "database_archive", map[string]any{"id": "d1"},
			with([]string{"database", "archive"}, tail, []string{"--", "d1"})},
		{"database_restore", "database_restore", map[string]any{"id": "d1"},
			with([]string{"database", "restore"}, tail, []string{"--", "d1"})},
		{"comment_list", "comment_list", map[string]any{"id": "abc", "all": true},
			with([]string{"comment", "list", "--all"}, tail, []string{"--", "abc"})},
		{"comment_create keeps a dash-led text positional", "comment_create", map[string]any{"text": "-hi there", "page": "abc"},
			with([]string{"comment", "create", "--page=abc"}, tail, []string{"--", "-hi there"})},
		{"comment_create in a discussion", "comment_create", map[string]any{"text": "re", "discussion": "dis"},
			with([]string{"comment", "create", "--discussion=dis"}, tail, []string{"--", "re"})},
		{"user_list", "user_list", map[string]any{"limit": 2},
			with([]string{"user", "list", "--limit=2"}, tail)},
		{"user_get", "user_get", map[string]any{"id": "u1"},
			with([]string{"user", "get"}, tail, []string{"--", "u1"})},
		{"user_me", "user_me", map[string]any{},
			with([]string{"user", "me"}, tail)},
		{"api GET with fields in key order", "api", map[string]any{"path": "users", "fields": map[string]string{"start_cursor": "x", "page_size": "5"}},
			with([]string{"api", "--field=page_size=5", "--field=start_cursor=x"}, tail, []string{"--", "users"})},
		{"api method is upper-cased", "api", map[string]any{"path": "pages/abc", "method": "patch"},
			with([]string{"api", "--method=PATCH"}, tail, []string{"--", "pages/abc"})},
		{"auth_status", "auth_status", map[string]any{},
			with([]string{"auth", "status"}, tail)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := h.call(t, tc.tool, tc.in)
			if res.IsError {
				t.Fatalf("IsError = true: %s", text(t, res))
			}
			if got := h.argv(t); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("argv mismatch\n got: %q\nwant: %q", got, tc.want)
			}
		})
	}
}

func TestAPI_BodyGoesThroughAnInputFile(t *testing.T) {
	h := newHarness(t)
	body := `{"properties":{"Name":{"title":[{"text":{"content":"한글"}}]}}}`
	res := h.call(t, "api", map[string]any{"path": "pages/abc", "method": "PATCH", "body": body})
	if res.IsError {
		t.Fatalf("IsError = true: %s", text(t, res))
	}
	var inputArg string
	for _, a := range h.argv(t) {
		if strings.HasPrefix(a, "--input=") {
			inputArg = a
		}
	}
	if inputArg == "" {
		t.Fatalf("no --input argument in %q", h.argv(t))
	}
	got, err := os.ReadFile(h.bodyFile)
	if err != nil {
		t.Fatalf("the body file was not read by the CLI: %v", err)
	}
	if string(got) != body {
		t.Errorf("body = %q, want %q", got, body)
	}
	if _, err := os.Stat(strings.TrimPrefix(inputArg, "--input=")); !os.IsNotExist(err) {
		t.Errorf("the temporary body file was not removed (stat err = %v)", err)
	}
}

func TestTools_RejectedInputNeverRunsTheCLI(t *testing.T) {
	cases := []struct {
		name string
		tool string
		in   map[string]any
		want string
	}{
		{"an @file value is not passed on", "page_create", map[string]any{"parent_page": "p", "properties": "@/etc/passwd"}, "properties"},
		{"standard input is not passed on", "database_query", map[string]any{"id": "d", "filter": "-"}, "filter"},
		{"a JSON array where an object is needed", "page_update", map[string]any{"id": "p", "properties": `[]`}, "JSON 객체"},
		{"an object where an array is needed", "block_append", map[string]any{"id": "b", "children": `{}`}, "JSON 배열"},
		{"broken JSON", "block_update", map[string]any{"id": "b", "content": `{"paragraph":`}, "content"},
		{"an empty id", "page_get", map[string]any{"id": "  "}, "id가 비어"},
		{"an empty comment", "comment_create", map[string]any{"text": "", "page": "p"}, "text가 비어"},
		{"an empty api path", "api", map[string]any{"path": ""}, "path가 비어"},
		{"archiving a block through block_update content", "block_update", map[string]any{"id": "b", "content": `{"archived":true}`}, "block_archive"},
		{"trashing a block through block_update content", "block_update", map[string]any{"id": "b", "content": `{"paragraph":{},"in_trash":true}`}, "block_archive"},
		{"archiving a block through block_update type", "block_update", map[string]any{"id": "b", "text": "x", "type": "archived"}, "block_archive"},
		{"archiving with another letter case", "block_update", map[string]any{"id": "b", "content": `{"Archived":true}`}, "block_archive"},
		{"trashing with another letter case", "block_update", map[string]any{"id": "b", "content": `{"IN_TRASH":true}`}, "block_archive"},
		{"archiving with an escaped key", "block_update", map[string]any{"id": "b", "content": `{"archived":true}`}, "block_archive"},
		{"archiving with a blank around the key", "block_update", map[string]any{"id": "b", "content": `{" archived ":true}`}, "block_archive"},
		{"archiving after a duplicate key", "block_update", map[string]any{"id": "b", "content": `{"archived":false,"archived":true}`}, "block_archive"},
		{"archiving through the type with another letter case", "block_update", map[string]any{"id": "b", "text": "x", "type": "In_Trash"}, "block_archive"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			res := h.call(t, tc.tool, tc.in)
			if !res.IsError {
				t.Fatalf("IsError = false, want a tool error")
			}
			if msg := text(t, res); !strings.Contains(msg, tc.want) {
				t.Errorf("error = %q, want it to contain %q", msg, tc.want)
			}
			if _, err := os.Stat(h.argvFile); !os.IsNotExist(err) {
				t.Errorf("the CLI ran although the input was rejected (stat err = %v)", err)
			}
		})
	}
}

// refuseArchiveInUpdate는 읽지 못한 content를 통과시키지 않고(fail-closed), 정상 편집은 막지 않는다.
func TestRefuseArchiveInUpdate(t *testing.T) {
	cases := []struct {
		name         string
		content, typ string
		refuse       bool
	}{
		{"a plain edit", `{"paragraph":{"rich_text":[]}}`, "", false},
		{"a text edit", "", "paragraph", false},
		{"a key that only starts like an archive field", `{"archived_note":{}}`, "", false},
		{"surrounding whitespace is fine", "  \n{\"paragraph\":{}}\t", "", false},
		{"an unreadable content is refused", `{"paragraph":`, "", true},
		{"a content that is not an object is refused", `["archived"]`, "", true},
		{"an archive key is refused", `{"archived":true}`, "", true},
		{"an archive key in other letter case is refused", `{"Archived":true}`, "", true},
		{"a trash key is refused", `{"in_trash":true}`, "", true},
		{"a trash type is refused", "", "in_trash", true},
		{"an archive type with blanks is refused", "", " ARCHIVED ", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := refuseArchiveInUpdate(tc.content, tc.typ)
			if (err != nil) != tc.refuse {
				t.Errorf("refuseArchiveInUpdate(%q, %q) error = %v, want refuse = %v", tc.content, tc.typ, err, tc.refuse)
			}
		})
	}
}

// CLI가 값을 파일·표준 입력으로 읽는 곳은 JSON 인자 플래그뿐이다 — 전부 @파일과 -를 막는다.
func TestTools_EveryJSONFlagRefusesAFileOrStdinValue(t *testing.T) {
	cases := []struct {
		tool, field string
		in          map[string]any
	}{
		{"page_create", "properties", map[string]any{"parent_page": "p"}},
		{"page_create", "children", map[string]any{"parent_page": "p"}},
		{"page_update", "properties", map[string]any{"id": "p"}},
		{"block_append", "children", map[string]any{"id": "b"}},
		{"block_update", "content", map[string]any{"id": "b"}},
		{"database_query", "filter", map[string]any{"id": "d"}},
		{"database_query", "sorts", map[string]any{"id": "d"}},
		{"database_add_row", "properties", map[string]any{"id": "d"}},
		{"database_add_row", "children", map[string]any{"id": "d"}},
		{"database_create", "properties", map[string]any{"parent_page": "p"}},
		{"database_update", "properties", map[string]any{"id": "d"}},
	}
	for _, tc := range cases {
		for _, v := range []string{"@/etc/hosts", "-"} {
			t.Run(tc.tool+"."+tc.field+"="+v, func(t *testing.T) {
				h := newHarness(t)
				in := map[string]any{tc.field: v}
				for k, x := range tc.in {
					in[k] = x
				}
				res := h.call(t, tc.tool, in)
				if !res.IsError {
					t.Fatalf("IsError = false, want a tool error")
				}
				if _, err := os.Stat(h.argvFile); !os.IsNotExist(err) {
					t.Errorf("the CLI ran with %s=%q (stat err = %v)", tc.field, v, err)
				}
			})
		}
	}
}

func TestTools_ClearingAPropertyValueIsNotARefusal(t *testing.T) {
	h := newHarness(t)
	res := h.call(t, "page_update", map[string]any{"id": "p", "properties": `{"Status":{"select":null}}`})
	if res.IsError {
		t.Fatalf("IsError = true: %s", text(t, res))
	}
}

func TestTools_CLIFailureSurfacesTheAgentError(t *testing.T) {
	cases := []struct {
		mode, tool, want string
		in               map[string]any
	}{
		{"notallowed", "page_archive", "not_allowed", map[string]any{"id": "abc"}},
		{"auth", "user_me", "auth: 프로필에 토큰이 없습니다", map[string]any{}},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			h := newHarness(t)
			t.Setenv("FAKE_MODE", tc.mode)
			res := h.call(t, tc.tool, tc.in)
			if !res.IsError {
				t.Fatal("IsError = false, want true")
			}
			if msg := text(t, res); !strings.Contains(msg, tc.want) {
				t.Errorf("error = %q, want it to contain %q", msg, tc.want)
			}
		})
	}
}

func TestTools_UnparsableOutputIsAToolError(t *testing.T) {
	h := newHarness(t)
	t.Setenv("FAKE_MODE", "garbage")
	res := h.call(t, "user_me", map[string]any{})
	if !res.IsError {
		t.Fatal("IsError = false, want true")
	}
}

func TestTools_SuccessReturnsTheCLIData(t *testing.T) {
	h := newHarness(t)
	res := h.call(t, "user_me", map[string]any{})
	if res.IsError {
		t.Fatalf("IsError = true: %s", text(t, res))
	}
	var data map[string]any
	if err := json.Unmarshal([]byte(text(t, res)), &data); err != nil {
		t.Fatalf("result is not JSON: %v", err)
	}
	if data["ok"] != true {
		t.Errorf("data = %v, want ok=true", data)
	}
}

func TestProfileList(t *testing.T) {
	h := newHarness(t)
	t.Setenv(configDataEnv, `default:
  token: SECRET-VALUE-1
profiles:
  work:
    token: SECRET-VALUE-2
    url: https://notion.example.test
  empty: {}
output:
  format: json
`)
	res := h.call(t, "profile_list", map[string]any{})
	if res.IsError {
		t.Fatalf("IsError = true: %s", text(t, res))
	}
	out := text(t, res)
	if strings.Contains(out, "SECRET-VALUE") {
		t.Fatalf("profile_list leaked a token: %s", out)
	}
	var got struct {
		Profiles []profileEntry `json:"profiles"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("result is not JSON: %v", err)
	}
	want := []profileEntry{
		{Name: "default", Default: true, TokenSet: true},
		{Name: "empty"},
		{Name: "work", URL: "https://notion.example.test", TokenSet: true},
	}
	if !reflect.DeepEqual(got.Profiles, want) {
		t.Errorf("profiles = %+v, want %+v", got.Profiles, want)
	}
}

func TestListProfiles_NoConfigIsJustTheDefault(t *testing.T) {
	got, err := listProfiles(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []profileEntry{{Name: "default", Default: true}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("profiles = %+v, want %+v", got, want)
	}
}

func TestListProfiles_BrokenYAMLDoesNotEchoTheContent(t *testing.T) {
	_, err := listProfiles([]byte("default: [SECRET-VALUE"))
	if err == nil {
		t.Fatal("want an error for broken YAML")
	}
	if strings.Contains(err.Error(), "SECRET-VALUE") {
		t.Errorf("the error echoes the configuration: %v", err)
	}
}

// database_update no longer refuses a null property itself: the CLI's allow list
// ("database update --remove-property") decides, and its not_allowed answer reaches the agent.
func TestDatabaseUpdate_NullPropertyIsLeftToTheCLIAllowList(t *testing.T) {
	props := `{"Old":null,"Keep":{"name":"K"}}`

	t.Run("closed: the CLI's not_allowed comes back and nothing is sent", func(t *testing.T) {
		h := newHarness(t)
		sent := filepath.Join(t.TempDir(), "sent")
		t.Setenv("FAKE_MODE", "nullgate")
		t.Setenv("SENT_FILE", sent)
		t.Setenv("ALLOW_NULL", "")
		res := h.call(t, "database_update", map[string]any{"id": "d", "properties": props})
		if !res.IsError {
			t.Fatal("IsError = false, want true")
		}
		msg := text(t, res)
		if !strings.Contains(msg, "not_allowed") || !strings.Contains(msg, "database update --remove-property") {
			t.Errorf("error = %q, want not_allowed and the allow-list entry name", msg)
		}
		if _, err := os.Stat(sent); err == nil {
			t.Error("the null property was sent although the CLI refused")
		}
	})

	t.Run("open: the null property reaches the CLI", func(t *testing.T) {
		h := newHarness(t)
		sent := filepath.Join(t.TempDir(), "sent")
		t.Setenv("FAKE_MODE", "nullgate")
		t.Setenv("SENT_FILE", sent)
		t.Setenv("ALLOW_NULL", "1")
		res := h.call(t, "database_update", map[string]any{"id": "d", "properties": props})
		if res.IsError {
			t.Fatalf("IsError = true: %s", text(t, res))
		}
		b, err := os.ReadFile(sent)
		if err != nil || !strings.Contains(string(b), `"Old":null`) {
			t.Errorf("sent = %q (%v), want the null property", b, err)
		}
	})

	t.Run("no null: an ordinary schema change goes through", func(t *testing.T) {
		h := newHarness(t)
		t.Setenv("FAKE_MODE", "nullgate")
		t.Setenv("SENT_FILE", filepath.Join(t.TempDir(), "sent"))
		t.Setenv("ALLOW_NULL", "")
		res := h.call(t, "database_update", map[string]any{"id": "d", "properties": `{"Keep":{"name":"K"}}`})
		if res.IsError {
			t.Fatalf("IsError = true: %s", text(t, res))
		}
	})
}

func TestDatabaseUpdate_DescriptionSaysItIsClosedByDefault(t *testing.T) {
	h := newHarness(t)
	list, err := h.session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range list.Tools {
		if tool.Name == "database_update" {
			for _, w := range []string{"allow.yaml", "--remove-property", "--change-type", "--remove-option", "in full"} {
				if !strings.Contains(tool.Description, w) {
					t.Errorf("description lacks %q: %q", w, tool.Description)
				}
			}
			return
		}
	}
	t.Fatal("database_update not registered")
}
