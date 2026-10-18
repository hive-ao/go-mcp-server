// @author Seok Kyun. Choi.
// @since 2026-10-18
package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func echoArgs(t *testing.T, session *mcp.ClientSession, tool string, args map[string]any) string {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil || res.IsError || len(res.Content) == 0 {
		t.Fatalf("CallTool(%s) failed: err=%v res=%+v", tool, err, res)
	}
	var data struct{ Args string }
	if err := json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &data); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return data.Args
}

func TestProfileInputBecomesGlobalFlag(t *testing.T) {
	session := connect(t, newFakeGA4CLI(t))

	got := echoArgs(t, session, "account_summaries", map[string]any{"profile": "shop"})
	if !strings.HasPrefix(got, "--profile shop account summaries") {
		t.Errorf("args = %q, want it to start with --profile shop", got)
	}
	got = echoArgs(t, session, "report_run", map[string]any{"metrics": []string{"sessions"}, "property": "123", "profile": "shop"})
	if !strings.HasPrefix(got, "--profile shop report run --property 123 --metrics sessions") {
		t.Errorf("args = %q, want it to start with --profile shop", got)
	}
	for _, args := range []map[string]any{
		{"metrics": []string{"sessions"}},
		{"metrics": []string{"sessions"}, "profile": ""},
	} {
		got = echoArgs(t, session, "report_run", args)
		if strings.Contains(got, "--profile") {
			t.Errorf("args = %q, must not contain --profile", got)
		}
	}
	got = echoArgs(t, session, "profile_list", map[string]any{})
	if !strings.HasPrefix(got, "config profile list") {
		t.Errorf("args = %q, want config profile list", got)
	}
}

func TestEveryCLIToolTakesProfile(t *testing.T) {
	session := connect(t, newFakeGA4CLI(t))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error: %v", err)
	}
	for _, tool := range res.Tools {
		b, _ := json.Marshal(tool.InputSchema)
		has := strings.Contains(string(b), `"profile"`)
		switch {
		case tool.Name == "profile_list":
			if has {
				t.Errorf("tool %s must not take profile", tool.Name)
			}
		case !has:
			t.Errorf("tool %s has no profile input", tool.Name)
		}
	}
}
