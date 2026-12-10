// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// fakeCLI stands in for brave-cli. It records its arguments (one per line) in
// $ARGV_FILE and the --input file in $BODY_FILE, then answers by $FAKE_MODE:
// "quota" and "notallowed" fail on standard error like the real CLI, anything
// else succeeds on standard output.
const fakeCLI = `#!/bin/sh
printf '%s\n' "$@" > "$ARGV_FILE"
for a in "$@"; do
  case "$a" in
    --input=*) cp "${a#--input=}" "$BODY_FILE" ;;
  esac
done
case "$FAKE_MODE" in
  quota)
    echo '{"status":"error","error":{"code":"quota","message":"요금제의 호출 한도를 넘었습니다 — 잠시 뒤 다시 시도하거나 요금제를 확인하세요"}}' >&2
    exit 5 ;;
  notallowed)
    echo '{"status":"error","error":{"code":"not_allowed","message":"api POST는 허용 목록에 없습니다"}}' >&2
    exit 2 ;;
  garbage)
    echo 'not json'
    exit 1 ;;
esac
echo '{"status":"success","data":{"ok":true,"rate_limit":{"remaining":"99"}}}'
`

type harness struct {
	session  *mcp.ClientSession
	argvFile string
	bodyFile string
}

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "brave-mcp-test", Version: "test"}, nil)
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

func newHarness(t *testing.T) *harness {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "brave-cli")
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

// call invokes a tool and returns its text and whether it is an error.
func (h *harness) call(t *testing.T, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := h.session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%s): %v", name, err)
	}
	if len(res.Content) == 0 {
		t.Fatalf("CallTool(%s): no content", name)
	}
	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content[0] = %T", res.Content[0])
	}
	return text.Text, res.IsError
}

// argv returns the arguments the fake CLI received on its last run.
func (h *harness) argv(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(h.argvFile)
	if err != nil {
		t.Fatalf("CLI가 실행되지 않았다: %v", err)
	}
	return strings.Split(strings.TrimRight(string(b), "\n"), "\n")
}

func (h *harness) ran() bool {
	_, err := os.Stat(h.argvFile)
	return err == nil
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// cliCommands maps every brave-cli command to the tool that wraps it. An empty
// tool means the command is deliberately not exposed (see the reason).
var cliCommands = map[string]string{
	"web":                "web_search",
	"news":               "news_search",
	"images":             "image_search",
	"videos":             "video_search",
	"suggest":            "suggest",
	"spellcheck":         "spellcheck",
	"summarize":          "summarize",
	"local pois":         "local_pois",
	"local descriptions": "local_descriptions",
	"api":                "api",
	"auth status":        "auth_status",
	"auth login":         "", // 토큰은 설정(하이브 키 저장소)으로 넣는다 — 에이전트가 저장하지 않는다
	"auth logout":        "", // 같은 이유
}

func TestToolsCoverEveryCLICommand(t *testing.T) {
	h := newHarness(t)
	list, err := h.session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	got := map[string]bool{}
	for _, tool := range list.Tools {
		got[tool.Name] = true
	}

	want := map[string]bool{}
	for cmd, tool := range cliCommands {
		if tool == "" {
			continue
		}
		want[tool] = true
		if !got[tool] {
			t.Errorf("CLI 명령 %q를 감싸는 툴 %q가 없다", cmd, tool)
		}
	}
	for name := range got {
		if !want[name] {
			t.Errorf("CLI 명령에 대응하지 않는 툴 %q", name)
		}
	}
}

func TestSchemasHaveDescriptions(t *testing.T) {
	h := newHarness(t)
	list, err := h.session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range list.Tools {
		if strings.TrimSpace(tool.Description) == "" {
			t.Errorf("툴 %s에 설명이 없다", tool.Name)
		}
	}
}

func TestArgumentAssembly(t *testing.T) {
	cases := []struct {
		name string
		tool string
		in   map[string]any
		want []string
	}{
		{"web: 플래그는 --이름=값, 질의는 -- 뒤, agent 플래그는 -- 앞", "web_search",
			map[string]any{"query": "go 1.26 릴리스", "count": 5, "country": "KR", "search_lang": "ko", "freshness": "pw", "spellcheck": false, "extra_snippets": true, "summary": true, "result_filter": "web,news"},
			[]string{"web", "--count=5", "--country=KR", "--search-lang=ko", "--freshness=pw", "--spellcheck=false", "--result-filter=web,news", "--extra-snippets", "--summary", "--agent", "--json", "--", "go 1.26 릴리스"}},
		{"web: 기본값은 아무 플래그도 붙이지 않는다", "web_search",
			map[string]any{"query": "brave"},
			[]string{"web", "--agent", "--json", "--", "brave"}},
		{"news", "news_search",
			map[string]any{"query": "반도체", "freshness": "pd", "offset": 2},
			[]string{"news", "--offset=2", "--freshness=pd", "--agent", "--json", "--", "반도체"}},
		{"images: offset·ui_lang·freshness는 없다", "image_search",
			map[string]any{"query": "cat", "count": 10, "safesearch": "strict"},
			[]string{"images", "--count=10", "--safesearch=strict", "--agent", "--json", "--", "cat"}},
		{"videos", "video_search",
			map[string]any{"query": "go", "ui_lang": "ko-KR"},
			[]string{"videos", "--ui-lang=ko-KR", "--agent", "--json", "--", "go"}},
		{"suggest", "suggest",
			map[string]any{"query": "bra", "count": 3, "lang": "en", "rich": true},
			[]string{"suggest", "--count=3", "--lang=en", "--rich", "--agent", "--json", "--", "bra"}},
		{"spellcheck", "spellcheck",
			map[string]any{"query": "helo wrld", "country": "US"},
			[]string{"spellcheck", "--country=US", "--agent", "--json", "--", "helo wrld"}},
		{"summarize: 질의", "summarize",
			map[string]any{"query": "rust vs go", "entity_info": true},
			[]string{"summarize", "--entity-info", "--agent", "--json", "--", "rust vs go"}},
		{"summarize: 키", "summarize",
			map[string]any{"key": "abc123"},
			[]string{"summarize", "--key=abc123", "--agent", "--json"}},
		{"local pois", "local_pois",
			map[string]any{"ids": []string{"id1", "id2"}},
			[]string{"local", "pois", "--agent", "--json", "--", "id1", "id2"}},
		{"local descriptions", "local_descriptions",
			map[string]any{"ids": []string{"id1"}},
			[]string{"local", "descriptions", "--agent", "--json", "--", "id1"}},
		{"api: 기본 GET", "api",
			map[string]any{"path": "web/search", "fields": map[string]any{"q": "brave", "count": "1"}},
			[]string{"api", "--field=count=1", "--field=q=brave", "--agent", "--json", "--", "web/search"}},
		{"api: 메서드는 대문자로", "api",
			map[string]any{"path": "web/search", "method": "head"},
			[]string{"api", "--method=HEAD", "--agent", "--json", "--", "web/search"}},
		{"auth status", "auth_status",
			map[string]any{},
			[]string{"auth", "status", "--agent", "--json"}},
		{"auth status --verify", "auth_status",
			map[string]any{"verify": true},
			[]string{"auth", "status", "--verify", "--agent", "--json"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			text, isErr := h.call(t, c.tool, c.in)
			if isErr {
				t.Fatalf("툴 오류: %s", text)
			}
			if got := h.argv(t); !equal(got, c.want) {
				t.Errorf("argv = %q\nwant   %q", got, c.want)
			}
			var data map[string]any
			if err := json.Unmarshal([]byte(text), &data); err != nil || data["ok"] != true {
				t.Errorf("CLI의 data가 그대로 돌아오지 않았다: %s (%v)", text, err)
			}
		})
	}
}

// brave-cli would read a query such as "-site:example.com foo" as flags unless
// it follows "--", and the agent flags must not end up inside the query.
func TestQueryStartingWithDashIsPositional(t *testing.T) {
	h := newHarness(t)
	if text, isErr := h.call(t, "web_search", map[string]any{"query": "-site:example.com --help foo"}); isErr {
		t.Fatalf("툴 오류: %s", text)
	}
	want := []string{"web", "--agent", "--json", "--", "-site:example.com --help foo"}
	if got := h.argv(t); !equal(got, want) {
		t.Errorf("argv = %q, want %q", got, want)
	}
}

func TestAPIBodyTravelsAsInputFile(t *testing.T) {
	h := newHarness(t)
	body := `{"q":"brave","count":1}`
	if text, isErr := h.call(t, "api", map[string]any{"path": "web/search", "method": "POST", "body": body}); isErr {
		t.Fatalf("툴 오류: %s", text)
	}
	argv := h.argv(t)
	var input string
	for _, a := range argv {
		if v, ok := strings.CutPrefix(a, "--input="); ok {
			input = v
		}
	}
	if input == "" || !strings.HasPrefix(filepath.Base(input), "brave-mcp-body-") {
		t.Fatalf("--input=<임시 파일>이 없다: %q", argv)
	}
	got, err := os.ReadFile(h.bodyFile)
	if err != nil || string(got) != body {
		t.Errorf("CLI가 받은 본문 = %q (%v), want %q", got, err, body)
	}
	if _, err := os.Stat(input); !os.IsNotExist(err) {
		t.Errorf("임시 본문 파일이 남았다: %s", input)
	}
}

func TestRejectedInputNeverRunsTheCLI(t *testing.T) {
	cases := []struct {
		name string
		tool string
		in   map[string]any
		want string
	}{
		{"빈 검색어", "web_search", map[string]any{"query": "  "}, "query"},
		{"빈 뉴스 검색어", "news_search", map[string]any{"query": ""}, "query"},
		{"질의와 키 모두 없음", "summarize", map[string]any{}, "필요"},
		{"질의와 키 둘 다", "summarize", map[string]any{"query": "a", "key": "b"}, "함께"},
		{"ids 없음", "local_pois", map[string]any{"ids": []string{}}, "1~20"},
		{"ids 21개", "local_descriptions", map[string]any{"ids": make([]string, 21)}, "1~20"},
		{"ids에 빈 값", "local_pois", map[string]any{"ids": []string{"a", " "}}, "빈 값"},
		{"api 경로 없음", "api", map[string]any{"path": " "}, "path"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			text, isErr := h.call(t, c.tool, c.in)
			if !isErr || !strings.Contains(text, c.want) {
				t.Fatalf("isErr=%v text=%q, want 오류에 %q", isErr, text, c.want)
			}
			if h.ran() {
				t.Error("잘못된 입력인데 CLI가 실행됐다")
			}
		})
	}
}

func TestQuotaErrorKeepsCodeAndGuidance(t *testing.T) {
	h := newHarness(t)
	t.Setenv("FAKE_MODE", "quota")
	text, isErr := h.call(t, "web_search", map[string]any{"query": "brave"})
	if !isErr {
		t.Fatal("429(quota)가 오류로 오지 않았다")
	}
	if !strings.HasPrefix(text, "quota: ") || !strings.Contains(text, "요금제") || !strings.Contains(text, "다시 시도") {
		t.Errorf("한도 안내가 분명하지 않다: %q", text)
	}
}

func TestClosedAPIMethodSurfacesNotAllowed(t *testing.T) {
	h := newHarness(t)
	t.Setenv("FAKE_MODE", "notallowed")
	text, isErr := h.call(t, "api", map[string]any{"path": "web/search", "method": "POST", "body": "{}"})
	if !isErr || !strings.HasPrefix(text, "not_allowed: ") {
		t.Fatalf("isErr=%v text=%q, want not_allowed 오류", isErr, text)
	}
}

func TestUnparsableOutputIsAToolError(t *testing.T) {
	h := newHarness(t)
	t.Setenv("FAKE_MODE", "garbage")
	text, isErr := h.call(t, "web_search", map[string]any{"query": "brave"})
	if !isErr || text == "" {
		t.Fatalf("isErr=%v text=%q", isErr, text)
	}
}

func TestMissingBinaryIsAToolError(t *testing.T) {
	session := connect(t, filepath.Join(t.TempDir(), "no-such-brave-cli"))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "web_search", Arguments: map[string]any{"query": "brave"}})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Error("실행 파일이 없는데 오류가 아니다")
	}
}

// TestRealCLICommandsAreCovered compares the tools with the commands of a real
// brave-cli. It is skipped unless BRAVE_MCP_CLI_BIN points at one.
func TestRealCLICommandsAreCovered(t *testing.T) {
	bin := os.Getenv("BRAVE_MCP_CLI_BIN")
	if bin == "" {
		t.Skip("BRAVE_MCP_CLI_BIN가 없어 건너뜀")
	}
	found := realCommands(t, bin, nil)
	sort.Strings(found)
	for _, cmd := range found {
		if _, ok := cliCommands[cmd]; !ok {
			t.Errorf("brave-cli 명령 %q가 cliCommands에 없다 — 툴을 만들거나 노출하지 않는 이유를 적는다", cmd)
		}
	}
	for cmd := range cliCommands {
		i := sort.SearchStrings(found, cmd)
		if i == len(found) || found[i] != cmd {
			t.Errorf("cliCommands의 %q가 brave-cli에 없다", cmd)
		}
	}
}
