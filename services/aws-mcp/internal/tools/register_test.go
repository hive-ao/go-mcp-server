// @author Seok Kyun. Choi.
// @since 2026-10-09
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

// newFakeAWSCLI writes a shell script standing in for aws-ro-cli: it echoes its
// own arguments back as the success data, so tests can assert argument assembly.
func newFakeAWSCLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "aws-ro-cli")
	script := `#!/bin/sh
printf '{"status":"success","data":{"args":"%s"}}\n' "$*"
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "aws-mcp-test", Version: "test"}, nil)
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
	return session
}

func TestRegisterAll_ListTools(t *testing.T) {
	session := connect(t, newFakeAWSCLI(t))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error: %v", err)
	}
	want := map[string]bool{
		"caller_identity": true, "ec2_instance_list": true, "ecs_service_list": true, "ecs_task_list": true,
		"logs_tail": true, "s3_object_list": true, "rds_instance_list": true, "ssm_parameter_list": true,
		"profile_list": true, "s3_object_delete": true,
	}
	if len(res.Tools) != len(want) {
		t.Errorf("ListTools() returned %d tools, want %d", len(res.Tools), len(want))
	}
	for _, tl := range res.Tools {
		if !want[tl.Name] {
			t.Errorf("unexpected tool %q", tl.Name)
		}
	}
}

func TestRegisterAll_ArgumentAssembly(t *testing.T) {
	session := connect(t, newFakeAWSCLI(t))

	cases := []struct {
		name string
		tool string
		in   map[string]any
		want string
	}{
		{"whoami", "caller_identity", map[string]any{}, "whoami"},
		{"whoami scoped", "caller_identity", map[string]any{"profile": "dev", "region": "ap-northeast-2"}, "whoami --profile dev --region ap-northeast-2"},
		{
			"ec2 filtered", "ec2_instance_list",
			map[string]any{"state": []string{"running", "stopped"}, "tags": []string{"env=prod", "team=a"}, "limit": 10, "profile": "dev"},
			"ec2 list --state running,stopped --tag env=prod --tag team=a --limit 10 --profile dev",
		},
		{"ec2 plain", "ec2_instance_list", map[string]any{}, "ec2 list"},
		{"ecs services", "ecs_service_list", map[string]any{"cluster": "main"}, "ecs services main"},
		{"ecs tasks", "ecs_task_list", map[string]any{"cluster": "main", "service": "web", "limit": 5}, "ecs tasks main --service web --limit 5"},
		{
			"logs", "logs_tail",
			map[string]any{"group": "/ecs/app", "since": "1h", "filter": "ERROR", "limit": 50, "region": "us-east-1"},
			"logs tail /ecs/app --since 1h --filter ERROR --limit 50 --region us-east-1",
		},
		{"s3", "s3_object_list", map[string]any{"bucket": "b", "prefix": "logs/"}, "s3 ls b --prefix logs/"},
		{"rds", "rds_instance_list", map[string]any{}, "rds list"},
		{"profiles", "profile_list", map[string]any{}, "config profile list"},
		{"ssm", "ssm_parameter_list", map[string]any{"path": "/app/prod/"}, "ssm list --path /app/prod/"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: c.tool, Arguments: c.in})
			if err != nil {
				t.Fatalf("CallTool() error: %v", err)
			}
			if res.IsError || len(res.Content) == 0 {
				t.Fatalf("CallTool() failed: %+v", res)
			}
			text, ok := res.Content[0].(*mcp.TextContent)
			if !ok {
				t.Fatalf("content[0] type = %T", res.Content[0])
			}
			var data map[string]any
			if err := json.Unmarshal([]byte(text.Text), &data); err != nil {
				t.Fatalf("unmarshal %q: %v", text.Text, err)
			}
			if got := data["args"]; got != c.want+" --agent --json" {
				t.Errorf("args = %q, want %q", got, c.want+" --agent --json")
			}
		})
	}
}

func TestS3ObjectDelete_Refused(t *testing.T) {
	// A missing binary proves the stub never executes the CLI.
	session := connect(t, "/nonexistent/aws-ro-cli")
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "s3_object_delete",
		Arguments: map[string]any{"bucket": "b", "key": "k"},
	})
	if err != nil {
		t.Fatalf("CallTool() error: %v", err)
	}
	if !res.IsError {
		t.Fatal("s3_object_delete must be refused")
	}
}

func TestEveryCLIToolTakesProfile(t *testing.T) {
	session := connect(t, newFakeAWSCLI(t))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error: %v", err)
	}
	for _, tl := range res.Tools {
		b, _ := json.Marshal(tl.InputSchema)
		has := strings.Contains(string(b), `"profile"`)
		switch {
		case tl.Name == "profile_list" || strings.HasSuffix(tl.Name, "_delete"):
			if has {
				t.Errorf("tool %s must not take profile", tl.Name)
			}
		case !has:
			t.Errorf("tool %s has no profile input", tl.Name)
		}
	}
}
