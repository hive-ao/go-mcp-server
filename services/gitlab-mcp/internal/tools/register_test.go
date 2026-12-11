// @author Seok Kyun. Choi.
// @since 2026-07-08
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

// newFakeGitlabCLI writes a shell script standing in for the real gitlab-cli
// binary: it answers "mr view 1" with a canned success envelope and anything
// else (including "mr view 999") with a structured error envelope, mirroring
// --agent --json output.
func newFakeGitlabCLI(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "gitlab-cli")
	script := `#!/bin/sh
case "$1 $2 $3" in
  "mr view 1") echo '{"status":"success","data":{"iid":1,"title":"fix bug"}}' ;;
  "project archive grp/app") echo '{"status":"success","data":{"path_with_namespace":"grp/app","archived":true}}' ;;
  "project unarchive grp/app") echo '{"status":"success","data":{"path_with_namespace":"grp/app","archived":false}}' ;;
  "pipeline create "*) a=$(printf '%s' "$*" | sed 's/"/\\"/g'); printf '{"status":"success","data":{"argv":"%s"}}\n' "$a" ;;
  "pipeline schedule "*|"project ci "*|"project trigger "*|"project variable "*) printf '{"status":"success","data":{"argv":"%s"}}\n' "$*" ;;
  *) echo '{"status":"error","error":{"code":"404","message":"not found"}}'; exit 4 ;;
esac
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func TestRegisterAll_ListToolsAndCallTool(t *testing.T) {
	bin := newFakeGitlabCLI(t)

	server := mcp.NewServer(&mcp.Implementation{Name: "gitlab-mcp-test", Version: "test"}, nil)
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
		const wantCount = 99
		if len(listResult.Tools) != wantCount {
			t.Errorf("ListTools() returned %d tools, want %d", len(listResult.Tools), wantCount)
		}
	})

	t.Run("calling a tool shells out and returns the CLI's data", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "mr_view",
			Arguments: map[string]any{"iid": 1},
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
		if data["title"] != "fix bug" {
			t.Errorf("CallTool() data[title] = %v, want %q", data["title"], "fix bug")
		}
	})

	t.Run("a CLI-reported failure surfaces as a tool error", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "mr_view",
			Arguments: map[string]any{"iid": 999},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if !callResult.IsError {
			t.Errorf("CallTool() IsError = false, want true for a not-found response")
		}
	})

	t.Run("project archive and unarchive shell out with the project path", func(t *testing.T) {
		for tool, want := range map[string]bool{"project_archive": true, "project_unarchive": false} {
			callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
				Name:      tool,
				Arguments: map[string]any{"project": "grp/app"},
			})
			if err != nil {
				t.Fatalf("CallTool(%s) error: %v", tool, err)
			}
			if callResult.IsError {
				t.Fatalf("CallTool(%s) IsError = true, want false", tool)
			}
			text, ok := callResult.Content[0].(*mcp.TextContent)
			if !ok {
				t.Fatalf("CallTool(%s) content[0] type = %T, want *mcp.TextContent", tool, callResult.Content[0])
			}
			var data map[string]any
			if err := json.Unmarshal([]byte(text.Text), &data); err != nil {
				t.Fatalf("failed to unmarshal %s result: %v", tool, err)
			}
			if data["archived"] != want {
				t.Errorf("CallTool(%s) data[archived] = %v, want %v", tool, data["archived"], want)
			}
		}
	})

	t.Run("schedule and CI settings tools pass their flags to the CLI", func(t *testing.T) {
		cases := []struct {
			tool string
			args map[string]any
			want string
		}{
			{"pipeline_schedule_list", map[string]any{"project": "grp/app"}, "pipeline schedule list --project grp/app"},
			{"pipeline_schedule_view", map[string]any{"id": 7}, "pipeline schedule view 7"},
			{"pipeline_schedule_create", map[string]any{
				"description": "expire", "ref": "main", "cron": "0 3 * * *", "cron_timezone": "Asia/Seoul",
				"active": false, "inputs": []string{"job=expire"}, "variables": []string{"A=1", "B=2"},
			}, "pipeline schedule create --description expire --ref main --cron 0 3 * * * --cron-timezone Asia/Seoul --active=false --input job=expire --var A=1 --var B=2"},
			{"pipeline_schedule_update", map[string]any{"id": 7, "cron": "0 4 * * *", "inputs": []string{"job=expire"}},
				"pipeline schedule update 7 --cron 0 4 * * * --input job=expire"},
			{"pipeline_schedule_update", map[string]any{"id": 7, "variables": []string{"A=1"}, "unset_variables": []string{"EPH_JOB", "OLD"}},
				"pipeline schedule update 7 --var A=1 --unset-var EPH_JOB --unset-var OLD"},
			{"pipeline_create", map[string]any{
				"project": "grp/app", "ref": "main", "variables": []string{"A=1"},
				"inputs": map[string]any{"job": "expire", "dry_run": true, "count": 3, "tags": []string{"a", "b"}},
			}, `pipeline create --project grp/app --ref main --var A=1 --input-json count=3 --input-json dry_run=true --input-json job="expire" --input-json tags=["a","b"] --yes`},
			{"pipeline_create", map[string]any{"ref": "main"}, "pipeline create --ref main --yes"},
			{"pipeline_schedule_run", map[string]any{"id": 7}, "pipeline schedule run 7 --yes"},
			{"project_ci_view", map[string]any{"project": "grp/app"}, "project ci view grp/app"},
			{"project_ci_update", map[string]any{
				"project": "grp/app", "pipeline_variables_minimum_override_role": "no_one_allowed", "default_git_depth": 0,
			}, "project ci update grp/app --default-git-depth=0 --pipeline-variables-minimum-override-role no_one_allowed"},
			{"project_trigger_list", map[string]any{"project": "grp/app"}, "project trigger list grp/app"},
			{"project_trigger_create", map[string]any{"project": "grp/app", "description": "notify", "out": "/tmp/tok"},
				"project trigger create grp/app --description notify --out /tmp/tok"},
			{"project_variable_list", map[string]any{"project": "grp/app"}, "project variable list grp/app"},
			{"project_variable_set", map[string]any{
				"project": "grp/app", "key": "EPH_NOTIFY_TOKEN", "value_file": "/tmp/tok",
				"protected": true, "masked": true, "type": "env_var", "environment_scope": "prod",
			}, "project variable set grp/app EPH_NOTIFY_TOKEN --value-file /tmp/tok --protected --masked --type env_var --environment-scope prod"},
			{"project_variable_set", map[string]any{"project": "grp/app", "key": "K", "value": "v", "raw": true},
				"project variable set grp/app K --value v --raw"},
		}
		for _, c := range cases {
			callResult, err := session.CallTool(ctx, &mcp.CallToolParams{Name: c.tool, Arguments: c.args})
			if err != nil {
				t.Fatalf("CallTool(%s) error: %v", c.tool, err)
			}
			if callResult.IsError {
				t.Fatalf("CallTool(%s) IsError = true, content: %v", c.tool, callResult.Content)
			}
			text := callResult.Content[0].(*mcp.TextContent).Text
			var data map[string]string
			if err := json.Unmarshal([]byte(text), &data); err != nil {
				t.Fatalf("failed to unmarshal %s result %q: %v", c.tool, text, err)
			}
			if want := c.want + " --agent --json"; data["argv"] != want {
				t.Errorf("%s argv = %q, want %q", c.tool, data["argv"], want)
			}
		}
	})

	t.Run("project_trigger_create without out fails before shelling out", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "project_trigger_create",
			Arguments: map[string]any{"project": "grp/app"},
		})
		if err == nil && !callResult.IsError {
			t.Fatal("CallTool() succeeded without out, want a schema validation failure")
		}
	})

	t.Run("variable and trigger delete tools are refused", func(t *testing.T) {
		cases := []struct {
			tool string
			args map[string]any
			want string
		}{
			{"project_variable_delete", map[string]any{"project": "grp/app", "key": "K"}, "Variables"},
			{"project_trigger_delete", map[string]any{"project": "grp/app", "id": 3}, "Pipeline trigger tokens"},
		}
		for _, c := range cases {
			tool, want := c.tool, c.want
			callResult, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: c.args})
			if err != nil {
				t.Fatalf("CallTool(%s) error: %v", tool, err)
			}
			if !callResult.IsError {
				t.Fatalf("CallTool(%s) IsError = false, want true", tool)
			}
			if text := callResult.Content[0].(*mcp.TextContent).Text; !strings.Contains(text, want) {
				t.Errorf("%s text = %q, want it to mention %q", tool, text, want)
			}
		}
	})

	t.Run("pipeline_schedule_delete is refused without shelling out", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "pipeline_schedule_delete",
			Arguments: map[string]any{"id": 7},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if !callResult.IsError {
			t.Fatal("CallTool() IsError = false, want true")
		}
		if text := callResult.Content[0].(*mcp.TextContent).Text; !strings.Contains(text, "Pipeline schedules") {
			t.Errorf("text = %q, want it to point to Build > Pipeline schedules", text)
		}
	})

	t.Run("delete tools with a CLI command call gitlab-cli (its allow list decides)", func(t *testing.T) {
		for _, c := range []struct {
			tool string
			args map[string]any
		}{
			{"mr_delete", map[string]any{"iid": 1, "project": "g/p"}},
			{"project_delete", map[string]any{"project": "g/p"}},
			{"group_delete", map[string]any{"group": "g"}},
			{"label_delete", map[string]any{"name": "bug", "group": "g"}},
			{"comment_delete", map[string]any{"mr_iid": 1, "note_id": 2}},
			{"issue_comment_delete", map[string]any{"issue_iid": 1, "note_id": 2}},
		} {
			res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: c.tool, Arguments: c.args})
			if err != nil {
				t.Fatalf("%s: CallTool() error: %v", c.tool, err)
			}
			// The fake CLI answers unknown commands with "404: not found" — reaching it
			// proves the tool shelled out instead of refusing on its own.
			text := res.Content[0].(*mcp.TextContent).Text
			if !res.IsError || !strings.Contains(text, "not found") {
				t.Errorf("%s: IsError=%v text=%q, want the CLI's answer", c.tool, res.IsError, text)
			}
		}
	})

	t.Run("delete tools without a CLI command stay refused without shelling out", func(t *testing.T) {
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "discussion_delete", Arguments: map[string]any{"mr_iid": 1, "discussion_id": "d1"}})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		text := res.Content[0].(*mcp.TextContent).Text
		if !res.IsError || strings.Contains(text, "not found") {
			t.Errorf("discussion_delete: IsError=%v text=%q, want the refusal message", res.IsError, text)
		}
	})
}
