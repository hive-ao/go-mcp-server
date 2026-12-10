// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// fakeCLI stands in for weather-cli: it records its arguments (one per line)
// in $ARGV_FILE and the --input file in $BODY_FILE, then answers by $FAKE_MODE.
const fakeCLI = `#!/bin/sh
printf '%s\n' "$@" > "$ARGV_FILE"
for a in "$@"; do
  case "$a" in
    --input=*) cp "${a#--input=}" "$BODY_FILE" ;;
  esac
done
case "$FAKE_MODE" in
  notfound)
    echo '{"status":"error","error":{"code":"not_found","message":"지명을 찾지 못했습니다 — 영문 이름이나 행정구역 전체 이름으로 다시"}}' >&2
    exit 4 ;;
  notallowed)
    echo '{"status":"error","error":{"code":"not_allowed","message":"api POST는 허용 목록에 없습니다"}}' >&2
    exit 2 ;;
  garbage)
    echo 'not json'
    exit 1 ;;
esac
echo '{"status":"success","data":{"ok":true,"attribution":"Weather data by Open-Meteo.com, CC BY 4.0"}}'
`

type harness struct {
	session  *mcp.ClientSession
	argvFile string
	bodyFile string
}

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "weather-mcp-test", Version: "test"}, nil)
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
	bin := filepath.Join(dir, "weather-cli")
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

// cliCommands maps every weather-cli command to the tool that wraps it. An
// empty tool means the command is deliberately not exposed.
var cliCommands = map[string]string{
	"forecast":    "forecast",
	"geocode":     "geocode",
	"air":         "air",
	"history":     "history",
	"api":         "api",
	"auth status": "", // 상업 키는 설정(하이브 키 저장소)으로 넣는다 — 에이전트가 볼 것이 없다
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
		if strings.TrimSpace(tool.Description) == "" {
			t.Errorf("툴 %s에 설명이 없다", tool.Name)
		}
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

func TestDescriptionsGuideTheAssistant(t *testing.T) {
	h := newHarness(t)
	list, _ := h.session.ListTools(context.Background(), nil)
	for _, tool := range list.Tools {
		switch tool.Name {
		case "forecast":
			for _, want := range []string{"raining", "place", "Seoul", "서울특별시"} {
				if !strings.Contains(tool.Description, want) {
					t.Errorf("forecast 설명에 %q가 없다", want)
				}
			}
		case "geocode":
			if !strings.Contains(tool.Description, "서울특별시") {
				t.Error("geocode 설명에 영문·전체 이름 안내가 없다")
			}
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
		{"forecast: 지명은 place 플래그로 바로", "forecast",
			map[string]any{"place": "Seoul"},
			[]string{"forecast", "--place=Seoul", "--agent", "--json"}},
		{"forecast: 전체 옵션", "forecast",
			map[string]any{"latitude": 37.57, "longitude": 126.98, "hourly": "temperature_2m", "daily": "temperature_2m_max", "days": 2, "past_days": 1, "timezone": "Asia/Seoul", "model": "icon_seamless", "temperature_unit": "fahrenheit", "wind_speed_unit": "ms", "precipitation_unit": "inch", "current": "weather_code"},
			[]string{"forecast", "--lat=37.57", "--lon=126.98", "--temperature-unit=fahrenheit", "--wind-speed-unit=ms", "--precipitation-unit=inch", "--current=weather_code", "--hourly=temperature_2m", "--daily=temperature_2m_max", "--days=2", "--past-days=1", "--timezone=Asia/Seoul", "--model=icon_seamless", "--agent", "--json"}},
		{"forecast: 0도 좌표는 보낸다", "forecast",
			map[string]any{"latitude": 0, "longitude": 0},
			[]string{"forecast", "--lat=0", "--lon=0", "--agent", "--json"}},
		{"forecast: 위치를 안 주면 플래그 없음(설정의 기본 위치)", "forecast",
			map[string]any{},
			[]string{"forecast", "--agent", "--json"}},
		{"air", "air",
			map[string]any{"place": "서울특별시", "current": "pm10,pm2_5", "days": 2, "domains": "cams_global"},
			[]string{"air", "--place=서울특별시", "--current=pm10,pm2_5", "--days=2", "--domains=cams_global", "--agent", "--json"}},
		{"history", "history",
			map[string]any{"place": "Busan", "start": "2024-07-01", "end": "2024-07-07", "daily": "precipitation_sum"},
			[]string{"history", "--place=Busan", "--start=2024-07-01", "--end=2024-07-07", "--daily=precipitation_sum", "--agent", "--json"}},
		{"geocode: 이름은 -- 뒤", "geocode",
			map[string]any{"name": "-weird", "count": 3, "language": "en", "country_code": "KR"},
			[]string{"geocode", "--count=3", "--language=en", "--country-code=KR", "--agent", "--json", "--", "-weird"}},
		{"api: GET", "api",
			map[string]any{"path": "v1/elevation", "fields": map[string]any{"longitude": "126.98", "latitude": "37.57"}},
			[]string{"api", "--field=latitude=37.57", "--field=longitude=126.98", "--agent", "--json", "--", "v1/elevation"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			text, isErr := h.call(t, c.tool, c.in)
			if isErr {
				t.Fatalf("툴 오류: %s", text)
			}
			if got := h.argv(t); !equal(got, c.want) {
				t.Errorf("argv\n got %q\nwant %q", got, c.want)
			}
			if !strings.Contains(text, "attribution") {
				t.Errorf("CLI 데이터가 그대로 돌아오지 않았다: %s", text)
			}
		})
	}
}

func TestInvalidInputNeverRunsTheCLI(t *testing.T) {
	cases := []struct {
		name string
		tool string
		in   map[string]any
	}{
		{"위도만", "forecast", map[string]any{"latitude": 1.0}},
		{"place와 좌표 동시", "forecast", map[string]any{"place": "Seoul", "latitude": 1.0, "longitude": 2.0}},
		{"history에 날짜 없음", "history", map[string]any{"place": "Seoul"}},
		{"geocode 빈 이름", "geocode", map[string]any{"name": "  "}},
		{"api 빈 경로", "api", map[string]any{"path": " "}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			if _, isErr := h.call(t, c.tool, c.in); !isErr {
				t.Error("오류여야 한다")
			}
			if h.ran() {
				t.Error("잘못된 입력인데 CLI가 실행됐다")
			}
		})
	}
}

func TestAPIBodyIsHandedOverAsFile(t *testing.T) {
	h := newHarness(t)
	h.call(t, "api", map[string]any{"path": "v1/forecast", "method": "post", "body": `{"a":1}`})
	got := h.argv(t)
	if got[0] != "api" || got[1] != "--method=POST" || !strings.HasPrefix(got[2], "--input=") {
		t.Errorf("argv = %q", got)
	}
	if b, _ := os.ReadFile(h.bodyFile); string(b) != `{"a":1}` {
		t.Errorf("body = %q", b)
	}
}

func TestCLIFailuresComeBackAsToolErrors(t *testing.T) {
	for mode, want := range map[string]string{"notfound": "not_found", "notallowed": "not_allowed", "garbage": "실행 실패"} {
		t.Run(mode, func(t *testing.T) {
			h := newHarness(t)
			t.Setenv("FAKE_MODE", mode)
			text, isErr := h.call(t, "forecast", map[string]any{"place": "서울"})
			if !isErr || !strings.Contains(text, want) {
				t.Errorf("isErr=%v text=%q, want %q", isErr, text, want)
			}
		})
	}
}
