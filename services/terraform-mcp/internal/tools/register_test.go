package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "terraform-mcp-test", Version: "test"}, nil)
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
	t.Cleanup(func() { session.Close() })
	return session
}

// fakeCLI echoes its argv back like terraform-cli's --agent envelope (only
// when --agent is given), refuses irreversible commands with not_allowed and
// fails validate with terraform-cli's diagnostics-carrying error.
func fakeCLI(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "terraform-cli")
	script := `#!/bin/sh
agent=0
for a in "$@"; do [ "$a" = "--agent" ] && agent=1; done
if [ $agent = 0 ]; then echo "human mode: $*"; exit 0; fi
case "$1 $2" in
  "apply "*|"destroy "*|"import "*|"taint "*|"force-unlock "*|"state rm"|"state mv"|"state push"|"state replace-provider"|"workspace delete")
    printf '{"status":"error","error":{"code":"not_allowed","message":"terraform-cli %s는 기본으로 막혀 있습니다"}}\n' "$1"; exit 3 ;;
  "validate "*)
    case "$*" in *--dir=bad*)
      echo '{"status":"error","error":{"code":"terraform","message":"terraform validate가 종료 코드 1로 끝났습니다: Missing name","exit_code":1,"diagnostics":[{"severity":"error","summary":"Missing name","filename":"main.tf","line":1}]}}'; exit 1 ;;
    esac ;;
esac
printf '{"status":"success","data":{"argv":"%s"}}\n' "$*"
`
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func callText(t *testing.T, s *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return res.Content[0].(*mcp.TextContent).Text, res.IsError
}

var guardedTools = []string{"apply", "destroy", "import", "state_rm", "state_mv", "state_push",
	"state_replace_provider", "taint", "force_unlock", "workspace_delete"}

func TestToolList(t *testing.T) {
	s := connect(t, fakeCLI(t))
	list, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	desc := map[string]string{}
	for _, tool := range list.Tools {
		got = append(got, tool.Name)
		desc[tool.Name] = tool.Description
		if tool.Name == "output" || tool.Name == "show" || tool.Name == "state_show" {
			schema, _ := json.Marshal(tool.InputSchema)
			if strings.Contains(string(schema), "sensitive") {
				t.Errorf("%s must not expose show-sensitive: %s", tool.Name, schema)
			}
		}
	}
	sort.Strings(got)
	want := []string{
		"apply", "destroy", "fmt", "force_unlock", "graph", "import", "init", "output", "plan", "providers",
		"show", "state_list", "state_mv", "state_push", "state_replace_provider", "state_rm", "state_show",
		"taint", "untaint", "validate", "version", "workspace_delete", "workspace_list", "workspace_new",
		"workspace_select", "workspace_show",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("tools (%d) = %v\nwant (%d) %v", len(got), got, len(want), want)
	}
	for _, name := range guardedTools {
		if !strings.Contains(desc[name], "closed by default") {
			t.Errorf("%s description must say closed by default: %q", name, desc[name])
		}
	}
}

func TestArgv(t *testing.T) {
	s := connect(t, fakeCLI(t))
	cases := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"version", map[string]any{}, "version --agent --json"},
		{"version", map[string]any{"dir": "infra"}, "version --dir=infra --agent --json"},
		{"init", map[string]any{"dir": "infra", "backend_config": []string{"backend.hcl", "key=a"}, "upgrade": true, "reconfigure": true},
			"init --dir=infra --backend-config=backend.hcl --backend-config=key=a --upgrade --reconfigure --agent --json"},
		{"validate", map[string]any{"dir": "infra"}, "validate --dir=infra --agent --json"},
		{"fmt", map[string]any{}, "fmt --agent --json"},
		{"fmt", map[string]any{"dir": "infra", "write": true, "recursive": true, "paths": []string{"main.tf"}}, "fmt --dir=infra --write --recursive main.tf --agent --json"},
		{"plan", map[string]any{}, "plan --agent --json"},
		{"plan", map[string]any{"dir": "infra", "out": "tfplan", "vars": []string{"n=-1"}, "var_files": []string{"prod.tfvars"}, "targets": []string{"a.b"}, "replace": []string{"c.d"}, "refresh_only": true, "destroy": true},
			"plan --dir=infra --out=tfplan --var=n=-1 --var-file=prod.tfvars --target=a.b --replace=c.d --refresh-only --destroy --agent --json"},
		{"show", map[string]any{"dir": "infra"}, "show --dir=infra --agent --json"},
		{"show", map[string]any{"file": "tfplan"}, "show tfplan --agent --json"},
		{"output", map[string]any{}, "output --agent --json"},
		{"output", map[string]any{"name": "url"}, "output url --agent --json"},
		{"state_list", map[string]any{"id": "i-1", "addresses": []string{"module.a"}}, "state list --id=i-1 module.a --agent --json"},
		{"state_show", map[string]any{"address": "aws_s3_bucket.logs"}, "state show aws_s3_bucket.logs --agent --json"},
		{"providers", map[string]any{}, "providers --agent --json"},
		{"graph", map[string]any{"type": "plan", "plan": "tfplan"}, "graph --type=plan --plan=tfplan --agent --json"},
		{"workspace_list", map[string]any{}, "workspace list --agent --json"},
		{"workspace_show", map[string]any{}, "workspace show --agent --json"},
		{"workspace_new", map[string]any{"name": "dev"}, "workspace new dev --agent --json"},
		{"workspace_select", map[string]any{"dir": "infra", "name": "dev"}, "workspace select --dir=infra dev --agent --json"},
		{"untaint", map[string]any{"address": "a.b"}, "untaint a.b --agent --json"},
	}
	for _, tc := range cases {
		text, isErr := callText(t, s, tc.tool, tc.args)
		if isErr {
			t.Errorf("%s %v: tool error %s", tc.tool, tc.args, text)
			continue
		}
		var got struct {
			Argv string `json:"argv"`
		}
		if err := json.Unmarshal([]byte(text), &got); err != nil {
			t.Errorf("%s: not agent JSON: %s", tc.tool, text)
			continue
		}
		if got.Argv != tc.want {
			t.Errorf("%s argv\n got %s\nwant %s", tc.tool, got.Argv, tc.want)
		}
	}
}

// TestGuardedArgv swaps in a fake that echoes even guarded commands, to check
// their argument assembly.
func TestGuardedArgv(t *testing.T) {
	p := filepath.Join(t.TempDir(), "terraform-cli")
	if err := os.WriteFile(p, []byte("#!/bin/sh\nprintf '{\"status\":\"success\",\"data\":{\"argv\":\"%s\"}}\\n' \"$*\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	s := connect(t, p)
	cases := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"apply", map[string]any{"dir": "infra", "plan_file": "tfplan"}, "apply --dir=infra tfplan --agent --json"},
		{"apply", map[string]any{"vars": []string{"a=1"}, "var_files": []string{"x.tfvars"}, "targets": []string{"a.b"}, "replace": []string{"c.d"}, "refresh_only": true},
			"apply --var=a=1 --var-file=x.tfvars --target=a.b --replace=c.d --refresh-only --agent --json"},
		{"destroy", map[string]any{"targets": []string{"a.b"}, "vars": []string{"a=1"}}, "destroy --var=a=1 --target=a.b --agent --json"},
		{"import", map[string]any{"address": "a.b", "id": "i-1", "var_files": []string{"x.tfvars"}}, "import a.b i-1 --var-file=x.tfvars --agent --json"},
		{"state_rm", map[string]any{"addresses": []string{"a.b", "c.d"}, "dry_run": true}, "state rm --dry-run a.b c.d --agent --json"},
		{"state_mv", map[string]any{"source": "a.b", "destination": "a.c"}, "state mv a.b a.c --agent --json"},
		{"state_push", map[string]any{"file": "s.tfstate", "force": true}, "state push --force s.tfstate --agent --json"},
		{"state_replace_provider", map[string]any{"from": "hashicorp/aws", "to": "acme/aws"}, "state replace-provider hashicorp/aws acme/aws --agent --json"},
		{"taint", map[string]any{"address": "a.b"}, "taint a.b --agent --json"},
		{"force_unlock", map[string]any{"lock_id": "abc"}, "force-unlock abc --agent --json"},
		{"workspace_delete", map[string]any{"name": "dev", "force": true}, "workspace delete --force dev --agent --json"},
	}
	for _, tc := range cases {
		text, isErr := callText(t, s, tc.tool, tc.args)
		var got struct {
			Argv string `json:"argv"`
		}
		if isErr || json.Unmarshal([]byte(text), &got) != nil || got.Argv != tc.want {
			t.Errorf("%s argv\n got %s\nwant %s", tc.tool, text, tc.want)
		}
	}
}

func TestGuardedReturnsCLIError(t *testing.T) {
	s := connect(t, fakeCLI(t))
	args := map[string]map[string]any{
		"apply": {}, "destroy": {}, "import": {"address": "a.b", "id": "1"}, "state_rm": {"addresses": []string{"a.b"}},
		"state_mv": {"source": "a.b", "destination": "a.c"}, "state_push": {"file": "s"},
		"state_replace_provider": {"from": "a", "to": "b"}, "taint": {"address": "a.b"},
		"force_unlock": {"lock_id": "x"}, "workspace_delete": {"name": "dev"},
	}
	for _, name := range guardedTools {
		text, isErr := callText(t, s, name, args[name])
		if !isErr || !strings.HasPrefix(text, "not_allowed: terraform-cli ") {
			t.Errorf("%s: want the CLI's not_allowed error, got isErr=%v %q", name, isErr, text)
		}
	}
}

func TestErrorKeepsDiagnostics(t *testing.T) {
	s := connect(t, fakeCLI(t))
	text, isErr := callText(t, s, "validate", map[string]any{"dir": "bad"})
	if !isErr || !strings.HasPrefix(text, "terraform: terraform validate가") || !strings.Contains(text, `"line":1`) {
		t.Errorf("want terraform error with diagnostics, got isErr=%v %q", isErr, text)
	}
}

func TestInputErrors(t *testing.T) {
	s := connect(t, fakeCLI(t))
	cases := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"output", map[string]any{"name": "--show-sensitive"}, "-로 시작"},
		{"state_show", map[string]any{"address": "--show-sensitive"}, "-로 시작"},
		{"show", map[string]any{"file": "-x"}, "-로 시작"},
		{"state_rm", map[string]any{"addresses": []string{}}, "하나 이상"},
		{"workspace_new", map[string]any{"name": ""}, "name 값이 필요"},
	}
	for _, tc := range cases {
		text, isErr := callText(t, s, tc.tool, tc.args)
		if !isErr || !strings.Contains(text, tc.want) {
			t.Errorf("%s %v: want input error containing %q, got isErr=%v %q", tc.tool, tc.args, tc.want, isErr, text)
		}
	}
}
