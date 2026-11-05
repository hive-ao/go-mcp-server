package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "sshman-mcp-test", Version: "test"}, nil)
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
	return session
}

// fakeCLI answers like sshman --agent: host connect is refused with a human
// command, rm is not_allowed, anything else echoes its argv.
func fakeCLI(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "sshman")
	script := `#!/bin/sh
case "$*" in
  *"host connect"*) echo '{"status":"error","error":{"code":"refused","message":"SSH 접속은 터미널이 필요한 대화형 세션입니다","human_command":"sshman host connect h1"}}'; exit 4 ;;
  *" rm "*) echo '{"status":"error","error":{"code":"not_allowed","message":"sshman tunnel rm은 에이전트 모드에서 기본으로 막혀 있습니다","human_command":"sshman tunnel rm t1"}}'; exit 4 ;;
esac
printf '{"status":"success","data":{"argv":"%s"}}\n' "$*"
`
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func call(t *testing.T, s *mcp.ClientSession, name string, args map[string]any) (*mcp.CallToolResult, string) {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res, res.Content[0].(*mcp.TextContent).Text
}

func TestToolsBuildArgs(t *testing.T) {
	s := connect(t, fakeCLI(t))
	list, err := s.ListTools(context.Background(), nil)
	if err != nil || len(list.Tools) != 13 {
		t.Fatalf("tools = %d err=%v", len(list.Tools), err)
	}
	cases := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"tunnel_list", map[string]any{}, "--agent --json tunnel list"},
		{"tunnel_list", map[string]any{"env": "dev"}, "--agent --json tunnel list --env dev"},
		{"tunnel_start", map[string]any{"name": "vault", "env": "dev"}, "--agent --json tunnel start vault --env dev"},
		{"tunnel_stop", map[string]any{"all": true}, "--agent --json tunnel stop --all"},
		{"tunnel_stop", map[string]any{"name": "vault"}, "--agent --json tunnel stop vault"},
		{"tunnel_open", map[string]any{"name": "vault"}, "--agent --json tunnel open vault"},
		{"host_list", map[string]any{}, "--agent --json host list"},
		// the agent flags come before "--", the ssh arguments after it
		{"tunnel_add", map[string]any{"name": "t1", "env": "dev", "command": "ssh", "ssh_args": []string{"-N", "-L", "1:h:1", "u@h"}},
			"--agent --json tunnel add t1 --env dev --command ssh -- -N -L 1:h:1 u@h"},
		{"tunnel_edit", map[string]any{"name": "t1", "new_name": "t2", "ssh_args": []string{"-N", "x"}},
			"--agent --json tunnel edit t1 --new-name t2 -- -N x"},
		{"host_add", map[string]any{"name": "h1", "hostname": "example.com", "user": "u", "port": "2222"},
			"--agent --json host add h1 --hostname example.com --user u --port 2222"},
		{"host_edit", map[string]any{"name": "h1", "new_env": "prod", "proxy_jump": "bastion"},
			"--agent --json host edit h1 --new-env prod --proxy-jump bastion"},
		{"host_rm", map[string]any{"name": "h1"}, "--agent --json host rm h1"},
		{"config_export_ssh", map[string]any{}, "--agent --json config export-ssh"},
	}
	for _, c := range cases {
		res, got := call(t, s, c.tool, c.args)
		if c.tool == "host_rm" || c.tool == "tunnel_rm" {
			continue
		}
		if res.IsError || !strings.Contains(got, `"argv":"`+c.want+`"`) {
			t.Errorf("%s %v:\n got %s\nwant %s", c.tool, c.args, got, c.want)
		}
	}
}

func TestRefusalsComeBackWithHumanCommand(t *testing.T) {
	s := connect(t, fakeCLI(t))
	res, got := call(t, s, "host_connect", map[string]any{"name": "h1"})
	if !res.IsError || !strings.Contains(got, "refused") || !strings.Contains(got, "sshman host connect h1") {
		t.Errorf("host_connect: %s", got)
	}
	res, got = call(t, s, "tunnel_rm", map[string]any{"name": "t1"})
	if !res.IsError || !strings.Contains(got, "not_allowed") || !strings.Contains(got, "sshman tunnel rm t1") {
		t.Errorf("tunnel_rm: %s", got)
	}
}

func TestBadInputIsRejectedBeforeCallingSshman(t *testing.T) {
	s := connect(t, fakeCLI(t))
	for tool, args := range map[string]map[string]any{
		"tunnel_start": {"name": "--all"},
		"tunnel_stop":  {},
		"tunnel_add":   {"name": "t1"},
		"tunnel_edit":  {"name": "t1", "new_name": "-x"},
		"host_add":     {"name": "h1"},
		"host_rm":      {"name": "-rf"},
		"tunnel_open":  {"name": ""},
	} {
		if res, _ := call(t, s, tool, args); !res.IsError {
			t.Errorf("%s %v must be rejected", tool, args)
		}
	}
}
