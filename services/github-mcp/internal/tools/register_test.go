// @author Seok Kyun. Choi.
// @since 2026-07-13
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

// newFakeGitHubCLI writes a shell script standing in for the real
// github-cli binary: it answers "repo view" with a canned success envelope
// and anything else with a structured error envelope, mirroring
// --agent --json output.
func newFakeGitHubCLI(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "github-cli")
	script := `#!/bin/sh
if [ "$3" = delete ] && { [ "$1 $2" = "issue comment" ] || [ "$1 $2" = "pr comment" ]; } || [ "$1 $2 $3" = "pr review delete" ]; then
  echo "{\"status\":\"error\",\"error\":{\"code\":1,\"message\":\"github-cli $1 $2 delete는 되돌릴 수 없는 작업이라 기본으로 막혀 있습니다 [argv: $*]\"}}"; exit 1
fi
case "$1 $2" in
  "repo view") echo '{"status":"success","data":{"name":"repo-a","full_name":"owner/repo-a"}}' ;;
  "repo archive") echo "{\"status\":\"success\",\"data\":{\"full_name\":\"$3\",\"archived\":true}}" ;;
  "variable set") echo "{\"status\":\"success\",\"data\":{\"name\":\"$3\",\"value\":\"$5\"}}" ;;
  "workflow run"|"workflow enable"|"actions permission"|"release list"|"release view"|"release create"|"release upload"|"secret list"|"api "*) echo "{\"status\":\"success\",\"data\":{\"argv\":\"$*\"}}" ;;
  "repo delete"|"label delete"|"variable delete") echo "{\"status\":\"error\",\"error\":{\"code\":1,\"message\":\"github-cli $1 $2는 되돌릴 수 없는 작업이라 기본으로 막혀 있습니다 [argv: $*]\"}}"; exit 1 ;;
  *) echo '{"status":"error","error":{"code":"404","message":"not found"}}'; exit 4 ;;
esac
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func TestRegisterAll_ListToolsAndCallTool(t *testing.T) {
	bin := newFakeGitHubCLI(t)

	server := mcp.NewServer(&mcp.Implementation{Name: "github-mcp-test", Version: "test"}, nil)
	RegisterAll(server, bin)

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

	t.Run("lists the full whitelist", func(t *testing.T) {
		listResult, err := session.ListTools(ctx, nil)
		if err != nil {
			t.Fatalf("ListTools() error: %v", err)
		}
		const wantCount = 64 // repo(6) + issue(9) + pr(13) + label(5) + webhook(1) + file(1) + workflow(1) + run(8) + variable(4) + workflow toggle/run(3) + actions(2) + profile(1) + release(4) + secret(1) + api(1)
		if len(listResult.Tools) != wantCount {
			t.Errorf("ListTools() returned %d tools, want %d", len(listResult.Tools), wantCount)
		}
	})

	t.Run("calling a tool shells out and returns the CLI's data", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "repo_view",
			Arguments: map[string]any{"repo": "owner/repo-a"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if len(callResult.Content) == 0 {
			t.Fatal("CallTool() returned no content")
		}
		text, ok := callResult.Content[0].(*mcp.TextContent)
		if !ok {
			t.Fatalf("CallTool() content[0] type = %T, want *mcp.TextContent", callResult.Content[0])
		}

		var data map[string]any
		if err := json.Unmarshal([]byte(text.Text), &data); err != nil {
			t.Fatalf("failed to unmarshal tool result: %v", err)
		}
		if data["name"] != "repo-a" {
			t.Errorf("CallTool() data = %v, want name=repo-a", data)
		}
	})

	t.Run("repo_archive passes the repository to repo archive", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "repo_archive",
			Arguments: map[string]any{"repo": "owner/repo-a"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if callResult.IsError {
			t.Fatalf("CallTool() IsError = true, want false: %v", callResult.Content)
		}
		text, ok := callResult.Content[0].(*mcp.TextContent)
		if !ok {
			t.Fatalf("CallTool() content[0] type = %T, want *mcp.TextContent", callResult.Content[0])
		}

		var data map[string]any
		if err := json.Unmarshal([]byte(text.Text), &data); err != nil {
			t.Fatalf("failed to unmarshal tool result: %v", err)
		}
		if data["full_name"] != "owner/repo-a" || data["archived"] != true {
			t.Errorf("CallTool() data = %v, want full_name=owner/repo-a archived=true", data)
		}
	})

	// callData calls a tool and returns the decoded data of its success envelope.
	callData := func(t *testing.T, name string, args map[string]any) map[string]any {
		t.Helper()
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatalf("CallTool(%s) error: %v", name, err)
		}
		if res.IsError {
			t.Fatalf("CallTool(%s) IsError = true: %v", name, res.Content)
		}
		text, ok := res.Content[0].(*mcp.TextContent)
		if !ok {
			t.Fatalf("CallTool(%s) content[0] type = %T", name, res.Content[0])
		}
		var data map[string]any
		if err := json.Unmarshal([]byte(text.Text), &data); err != nil {
			t.Fatalf("failed to unmarshal %s result: %v", name, err)
		}
		return data
	}

	t.Run("variable_set passes name and value", func(t *testing.T) {
		data := callData(t, "variable_set", map[string]any{"repo": "owner/repo-a", "name": "DEPLOY_ENV", "value": "prod"})
		if data["name"] != "DEPLOY_ENV" || data["value"] != "prod" {
			t.Errorf("variable_set data = %v, want name=DEPLOY_ENV value=prod", data)
		}
	})

	t.Run("workflow_run passes workflow, ref and inputs", func(t *testing.T) {
		data := callData(t, "workflow_run", map[string]any{"workflow": "deploy.yml", "ref": "main", "inputs": []string{"env=prod", "dry=true"}})
		argv, _ := data["argv"].(string)
		for _, want := range []string{"workflow run deploy.yml", "--ref main", "--input env=prod", "--input dry=true"} {
			if !strings.Contains(argv, want) {
				t.Errorf("workflow_run argv = %q, want it to contain %q", argv, want)
			}
		}
	})

	t.Run("workflow_enable passes the workflow", func(t *testing.T) {
		data := callData(t, "workflow_enable", map[string]any{"workflow": "ci.yml"})
		if argv, _ := data["argv"].(string); !strings.Contains(argv, "workflow enable ci.yml") {
			t.Errorf("workflow_enable argv = %q", argv)
		}
	})

	t.Run("actions_permission_update passes explicit false and only set fields", func(t *testing.T) {
		data := callData(t, "actions_permission_update", map[string]any{"enabled": false, "default_workflow_permissions": "read"})
		argv, _ := data["argv"].(string)
		for _, want := range []string{"actions permission update", "--enabled=false", "--default-workflow-permissions read"} {
			if !strings.Contains(argv, want) {
				t.Errorf("actions_permission_update argv = %q, want it to contain %q", argv, want)
			}
		}
		if strings.Contains(argv, "--allowed-actions") || strings.Contains(argv, "--verified-allowed") {
			t.Errorf("actions_permission_update argv = %q, must not pass unset fields", argv)
		}
	})

	t.Run("irreversible tools call the CLI, which decides via its allow list", func(t *testing.T) {
		for _, c := range []struct {
			tool string
			args map[string]any
			want string
		}{
			{"repo_delete", map[string]any{"repo": "owner/repo-a"}, "repo delete owner/repo-a"},
			{"label_delete", map[string]any{"repo": "o/r", "name": "bug"}, "label delete bug --repo o/r"},
			{"variable_delete", map[string]any{"name": "DEPLOY_ENV"}, "variable delete DEPLOY_ENV"},
			{"issue_comment_delete", map[string]any{"repo": "o/r", "number": 1, "comment_id": 9}, "issue comment delete --repo o/r --agent --json -- 1 9"},
			{"pr_comment_delete", map[string]any{"repo": "o/r", "number": 2, "comment_id": 9}, "pr comment delete --repo o/r --agent --json -- 2 9"},
			{"pr_review_delete", map[string]any{"repo": "o/r", "number": 2, "comment_id": 9}, "pr review delete --repo o/r --agent --json -- 2 9"},
		} {
			res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: c.tool, Arguments: c.args})
			if err != nil {
				t.Fatalf("%s: CallTool() error: %v", c.tool, err)
			}
			if !res.IsError {
				t.Fatalf("%s: IsError = false, want the CLI refusal", c.tool)
			}
			text := res.Content[0].(*mcp.TextContent).Text
			if !strings.Contains(text, "기본으로 막혀") || !strings.Contains(text, c.want) {
				t.Errorf("%s: text = %q, want the CLI refusal for %q", c.tool, text, c.want)
			}
		}
	})

	t.Run("release, secret and api tools assemble CLI arguments", func(t *testing.T) {
		for _, c := range []struct {
			tool string
			args map[string]any
			want string
		}{
			{"release_list", map[string]any{"repo": "o/r", "limit": 5}, "release list --repo o/r --limit 5"},
			{"release_view", map[string]any{"tag": "v1"}, "release view v1"},
			{"release_create", map[string]any{"tag": "v2", "files": []string{"/tmp/a", "/tmp/b"}, "notes": "n", "draft": true, "latest": "false"}, "release create v2 --notes n --draft --latest false /tmp/a /tmp/b"},
			{"release_upload", map[string]any{"tag": "v2", "files": []string{"/tmp/a"}, "clobber": true}, "release upload v2 --clobber /tmp/a"},
			{"secret_list", map[string]any{"env": "prod"}, "secret list --env prod"},
			{"api_get", map[string]any{"path": "repos/{owner}/{repo}/commits", "query": []string{"per_page=5"}, "paginate": true}, "api repos/{owner}/{repo}/commits -f per_page=5 --paginate"},
		} {
			res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: c.tool, Arguments: c.args})
			if err != nil || res.IsError {
				t.Fatalf("%s: err=%v res=%+v", c.tool, err, res)
			}
			text := res.Content[0].(*mcp.TextContent).Text
			if !strings.Contains(text, c.want) {
				t.Errorf("%s: argv %q, want %q", c.tool, text, c.want)
			}
		}
	})

	t.Run("a CLI-reported failure surfaces as a tool error", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "issue_list",
			Arguments: map[string]any{"repo": "owner/repo-a"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if !callResult.IsError {
			t.Errorf("CallTool() IsError = false, want true for a command-level failure")
		}
	})

}
