// @author Seok Kyun. Choi.
// @since 2026-10-17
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

// newEchoKafkaCLI writes a fake kafka-cli that returns its own argv as the
// envelope's data, so a test can see exactly which arguments were passed.
func newEchoKafkaCLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "kafka-cli")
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
	server := mcp.NewServer(&mcp.Implementation{Name: "kafka-mcp-test", Version: "test"}, nil)
	RegisterAll(server, newEchoKafkaCLI(t))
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

	got := echoArgv(t, session, "topic_view", map[string]any{"name": "orders", "profile": "prod"})
	if !strings.HasPrefix(got, "--profile prod topic view orders") {
		t.Errorf("argv = %q, want it to start with --profile prod", got)
	}
	got = echoArgv(t, session, "cluster_info", map[string]any{"profile": "prod"})
	if !strings.HasPrefix(got, "--profile prod cluster info") {
		t.Errorf("argv = %q, want it to start with --profile prod", got)
	}
	got = echoArgv(t, session, "message_peek", map[string]any{"topic": "orders", "partition": 0, "profile": "prod"})
	if !strings.HasPrefix(got, "--profile prod message peek orders --partition 0") {
		t.Errorf("argv = %q, want it to start with --profile prod", got)
	}
	for _, args := range []map[string]any{
		{"name": "orders"},
		{"name": "orders", "profile": ""},
	} {
		got = echoArgv(t, session, "topic_view", args)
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
		refused := strings.HasSuffix(tool.Name, "_delete")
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
