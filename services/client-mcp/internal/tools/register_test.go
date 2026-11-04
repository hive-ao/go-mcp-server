package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "client-mcp-test", Version: "test"}, nil)
	RegisterAll(server, bin)
	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, t1, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "test"}, nil).Connect(ctx, t2, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// fakeCLI echoes its argv; "http DELETE" comes back as client-cli's
// not_allowed error.
func fakeCLI(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "client-cli")
	script := `#!/bin/sh
if [ "$1" = http ] && [ "$2" = DELETE ]; then
  echo '{"status":"error","error":{"code":"not_allowed","message":"client-cli http DELETE는 기본으로 막혀 있습니다"}}'; exit 2
fi
printf '{"status":"success","data":{"argv":"%s"}}\n' "$*"
`
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func call(t *testing.T, s *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return res
}

func text(res *mcp.CallToolResult) string { return res.Content[0].(*mcp.TextContent).Text }

func TestToolList(t *testing.T) {
	list, err := connect(t, fakeCLI(t)).ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
		if strings.Contains(string(mustJSON(t, tool.InputSchema)), "show") {
			t.Errorf("%s must not expose --show-secrets", tool.Name)
		}
	}
	if strings.Join(names, ",") != "dns_lookup,http_request,tcp_send,tls_inspect,udp_send,websocket" {
		t.Errorf("tools = %v", names)
	}
}

func TestArgv(t *testing.T) {
	s := connect(t, fakeCLI(t))
	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{"http_request", map[string]any{"method": "get", "url": "https://example.com"},
			"http GET https://example.com --agent --json"},
		{"http_request", map[string]any{
			"method": "POST", "url": "https://api.example.com/items",
			"headers": []string{"Authorization: Bearer x", "X-A: 1"}, "data": "a=1", "data_file": "./b.bin", "json_body": `{}`,
			"form": []string{"name=a", "file=@./a.png"}, "timeout": "5s", "follow": true, "max_redirects": 3, "insecure": true,
			"output": "./out", "max_body": 100, "include": true, "fail": true,
		}, "http POST https://api.example.com/items --header Authorization: Bearer x --header X-A: 1 --data a=1 --data-file ./b.bin --json-body {} " +
			"--form name=a --form file=@./a.png --timeout 5s --follow --max-redirects 3 --insecure --output ./out --max-body 100 --include --fail --agent --json"},
		{"tcp_send", map[string]any{"address": "127.0.0.1:6379"}, "tcp 127.0.0.1:6379 --agent --json"},
		{"tcp_send", map[string]any{"address": "h:25", "send": "PING", "recv": true, "max_bytes": 10, "timeout": "3s", "read_timeout": "1s"},
			"tcp h:25 --send PING --recv --max-bytes 10 --timeout 3s --read-timeout 1s --agent --json"},
		{"udp_send", map[string]any{"address": "h:9", "send": "ping"}, "udp h:9 --send ping --agent --json"},
		{"udp_send", map[string]any{"address": "h:9", "send": "ping", "count": 2, "max_bytes": 512, "timeout": "3s", "read_timeout": "1s"},
			"udp h:9 --send ping --count 2 --max-bytes 512 --timeout 3s --read-timeout 1s --agent --json"},
		{"tls_inspect", map[string]any{"address": "example.com"}, "tls example.com --agent --json"},
		{"tls_inspect", map[string]any{"address": "10.0.0.5:8443", "servername": "api.example.com", "alpn": []string{"h2", "http/1.1"}, "timeout": "3s"},
			"tls 10.0.0.5:8443 --servername api.example.com --alpn h2,http/1.1 --timeout 3s --agent --json"},
		{"dns_lookup", map[string]any{"name": "example.com"}, "dns example.com --agent --json"},
		{"dns_lookup", map[string]any{"name": "example.com", "type": "mx", "server": "1.1.1.1", "timeout": "2s"},
			"dns example.com --type MX --server 1.1.1.1 --timeout 2s --agent --json"},
		{"websocket", map[string]any{"url": "ws://h/ws"}, "ws ws://h/ws --agent --json"},
		{"websocket", map[string]any{"url": "ws://h/ws", "count": 0}, "ws ws://h/ws --count 0 --agent --json"},
		{"websocket", map[string]any{
			"url": "wss://h/ws", "headers": []string{"X-A: 1"}, "send": []string{"a", "b"}, "binary": true, "count": 5,
			"subprotocol": []string{"v1", "v2"}, "max_bytes": 64, "timeout": "30s", "insecure": true,
		}, "ws wss://h/ws --header X-A: 1 --send a --send b --binary --count 5 --subprotocol v1,v2 --max-bytes 64 --timeout 30s --insecure --agent --json"},
	}
	for _, c := range cases {
		res := call(t, s, c.name, c.args)
		if res.IsError || !strings.Contains(text(res), `"argv":"`+c.want+`"`) {
			t.Errorf("%s: got %s\nwant %s", c.name, text(res), c.want)
		}
	}
}

func TestHTTPDeleteBlockedByCLI(t *testing.T) {
	res := call(t, connect(t, fakeCLI(t)), "http_request", map[string]any{"method": "delete", "url": "https://api.example.com/items/1"})
	if !res.IsError || !strings.Contains(text(res), "not_allowed") || !strings.Contains(text(res), "http DELETE") {
		t.Errorf("DELETE must come back as the CLI's not_allowed error: %s", text(res))
	}
}
