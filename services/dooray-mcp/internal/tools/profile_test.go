// @author Seok Kyun. Choi.
// @since 2026-10-14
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

// newEchoDoorayCLI writes a fake dooray-cli that returns its own argv as the
// envelope's data, so a test can see exactly which arguments were passed.
func newEchoDoorayCLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dooray-cli")
	script := `#!/bin/sh
printf '{"status":"success","data":{"argv":"%s"}}\n' "$*"
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func connectEcho(t *testing.T) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "dooray-mcp-test", Version: "test"}, nil)
	RegisterAll(server, newEchoDoorayCLI(t))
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

func echoArgv(t *testing.T, session *mcp.ClientSession, tool string, args map[string]any) string {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil || res.IsError || len(res.Content) == 0 {
		t.Fatalf("CallTool(%s) failed: err=%v res=%+v", tool, err, res)
	}
	var data struct{ Argv string }
	if err := json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &data); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return data.Argv
}

func TestProfileInputBecomesGlobalFlag(t *testing.T) {
	session := connectEcho(t)

	got := echoArgv(t, session, "post_get", map[string]any{"project": "P", "id": "1", "profile": "work"})
	if !strings.HasPrefix(got, "--profile work post get") {
		t.Errorf("argv = %q, want it to start with --profile work", got)
	}
	got = echoArgv(t, session, "member_me", map[string]any{"profile": "work"})
	if !strings.HasPrefix(got, "--profile work member me") {
		t.Errorf("argv = %q, want it to start with --profile work", got)
	}
	for _, args := range []map[string]any{
		{"project": "P", "id": "1"},
		{"project": "P", "id": "1", "profile": ""},
	} {
		got = echoArgv(t, session, "post_get", args)
		if strings.Contains(got, "--profile") {
			t.Errorf("argv = %q, must not contain --profile", got)
		}
	}
	got = echoArgv(t, session, "post_comment_delete", map[string]any{"project": "P", "id": "1", "log_id": "L", "profile": "work"})
	if !strings.HasPrefix(got, "--profile work post comment delete --project P --agent --json -- 1 L") {
		t.Errorf("argv = %q, want post comment delete forwarded to the CLI", got)
	}
	got = echoArgv(t, session, "profile_list", map[string]any{})
	if !strings.HasPrefix(got, "config profile list") {
		t.Errorf("argv = %q, want config profile list", got)
	}
}

func TestEveryCLIToolTakesProfile(t *testing.T) {
	session := connectEcho(t)
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error: %v", err)
	}
	for _, tool := range res.Tools {
		b, _ := json.Marshal(tool.InputSchema)
		has := strings.Contains(string(b), `"profile"`)
		refused := strings.HasSuffix(tool.Name, "_delete") && tool.Name != "post_comment_delete" // 가드 뒤 CLI 툴이라 profile을 받는다
		switch {
		case tool.Name == "profile_list" || refused:
			if has {
				t.Errorf("tool %s must not take profile", tool.Name)
			}
		case !has:
			t.Errorf("tool %s has no profile input", tool.Name)
		}
	}
}
