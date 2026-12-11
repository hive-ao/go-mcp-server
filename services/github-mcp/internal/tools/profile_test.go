// @author Seok Kyun. Choi.
// @since 2026-10-18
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

// newEchoGitHubCLI writes a fake github-cli that returns its own argv as the
// envelope's data, so a test can see exactly which arguments were passed.
func newEchoGitHubCLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "github-cli")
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
	server := mcp.NewServer(&mcp.Implementation{Name: "github-mcp-test", Version: "test"}, nil)
	RegisterAll(server, newEchoGitHubCLI(t))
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

	got := echoArgv(t, session, "repo_view", map[string]any{"repo": "o/r", "profile": "work"})
	if !strings.HasPrefix(got, "--profile work repo view o/r") {
		t.Errorf("argv = %q, want it to start with --profile work", got)
	}
	got = echoArgv(t, session, "pr_list", map[string]any{"repo": "o/r", "state": "open", "profile": "ghe"})
	if !strings.HasPrefix(got, "--profile ghe pr list --repo o/r --state open") {
		t.Errorf("argv = %q, want it to start with --profile ghe", got)
	}
	for _, args := range []map[string]any{
		{"repo": "o/r"},
		{"repo": "o/r", "profile": ""},
	} {
		got = echoArgv(t, session, "repo_view", args)
		if strings.Contains(got, "--profile") {
			t.Errorf("argv = %q, must not contain --profile", got)
		}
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
		// _delete tools now call github-cli (closed by its allow list) and take a profile like any other tool.
		switch {
		case tool.Name == "profile_list" || tool.Name == "pr_delete": // pr_delete는 항상-거부 툴
			if has {
				t.Errorf("tool %s must not take profile", tool.Name)
			}
		case !has:
			t.Errorf("tool %s has no profile input", tool.Name)
		}
	}
}
