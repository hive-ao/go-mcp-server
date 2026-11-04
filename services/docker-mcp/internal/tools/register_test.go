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
	server := mcp.NewServer(&mcp.Implementation{Name: "docker-mcp-test", Version: "test"}, nil)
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

// fakeCLI echoes its argv back like docker-cli's --agent envelope. Like the
// real CLI it answers in agent mode only when --agent comes before "--" (after
// it, the words belong to the container command), and refuses irreversible
// commands with not_allowed.
func fakeCLI(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "docker-cli")
	script := `#!/bin/sh
agent=0
for a in "$@"; do
  [ "$a" = "--" ] && break
  [ "$a" = "--agent" ] && agent=1
done
if [ $agent = 0 ]; then echo "human mode: $*"; exit 0; fi
case "$1 $2" in
  "rm "*|"rmi "*|"kill "*|"push "*|"system prune"|"volume rm"|"compose rm")
    printf '{"status":"error","error":{"code":"not_allowed","message":"docker-cli %s는 기본으로 막혀 있습니다"}}\n' "$1"; exit 2 ;;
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
	}
	sort.Strings(got)
	want := []string{
		"build", "builder_prune", "compose_config", "compose_down", "compose_ps", "compose_rm", "compose_up",
		"container_prune", "cp", "diff", "exec", "history", "image_prune", "images", "info", "inspect", "kill",
		"logs", "network_create", "network_ls", "network_prune", "network_rm", "port", "ps", "pull", "push",
		"restart", "rm", "rmi", "run", "start", "stats", "stop", "system_prune", "tag", "top", "version",
		"volume_create", "volume_ls", "volume_prune", "volume_rm",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("tools (%d) = %v\nwant (%d) %v", len(got), got, len(want), want)
	}
	for _, name := range []string{"rm", "rmi", "kill", "push", "system_prune", "image_prune", "container_prune",
		"volume_prune", "network_prune", "builder_prune", "volume_rm", "network_rm", "compose_rm", "compose_down"} {
		if !strings.Contains(desc[name], "closed by default") {
			t.Errorf("%s description must say closed by default: %q", name, desc[name])
		}
	}
}

func TestArgv(t *testing.T) {
	s := connect(t, fakeCLI(t))
	compose := map[string]any{"files": []string{"a.yaml", "b.yaml"}, "project_directory": "/app", "project_name": "demo"}
	with := func(base map[string]any, extra map[string]any) map[string]any {
		m := map[string]any{}
		for k, v := range base {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	const cf = "--file=a.yaml --file=b.yaml --project-directory=/app --project-name=demo"
	cases := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"ps", map[string]any{}, "ps --agent --json"},
		{"ps", map[string]any{"all": true, "filters": []string{"status=running", "name=web"}}, "ps --all --filter=status=running --filter=name=web --agent --json"},
		{"images", map[string]any{"repository": "nginx", "all": true, "filters": []string{"dangling=true"}}, "images nginx --all --filter=dangling=true --agent --json"},
		{"inspect", map[string]any{"names": []string{"web", "db"}, "type": "container"}, "inspect web db --type=container --agent --json"},
		{"logs", map[string]any{"container": "web"}, "logs web --agent --json"},
		{"logs", map[string]any{"container": "web", "tail": 50, "since": "10m", "until": "1m", "timestamps": true}, "logs web --tail=50 --since=10m --until=1m --timestamps --agent --json"},
		{"stats", map[string]any{}, "stats --agent --json"},
		{"stats", map[string]any{"containers": []string{"web"}}, "stats web --agent --json"},
		{"version", map[string]any{}, "version --agent --json"},
		{"info", map[string]any{}, "info --agent --json"},
		{"top", map[string]any{"container": "web"}, "top web --agent --json"},
		{"port", map[string]any{"container": "web", "port": "80/tcp"}, "port web 80/tcp --agent --json"},
		{"diff", map[string]any{"container": "web"}, "diff web --agent --json"},
		{"history", map[string]any{"image": "nginx"}, "history nginx --agent --json"},
		{"network_ls", map[string]any{"filters": []string{"driver=bridge"}}, "network ls --filter=driver=bridge --agent --json"},
		{"volume_ls", map[string]any{}, "volume ls --agent --json"},
		{"compose_ps", with(compose, map[string]any{"services": []string{"web"}, "all": true}), "compose ps " + cf + " --all web --agent --json"},
		{"compose_ps", map[string]any{}, "compose ps --agent --json"},
		{"compose_config", compose, "compose config " + cf + " --agent --json"},
		{"start", map[string]any{"containers": []string{"a", "b"}}, "start a b --agent --json"},
		{"stop", map[string]any{"containers": []string{"a"}}, "stop a --agent --json"},
		{"restart", map[string]any{"containers": []string{"a"}}, "restart a --agent --json"},
		{"pull", map[string]any{"image": "nginx:1", "platform": "linux/amd64"}, "pull nginx:1 --platform=linux/amd64 --agent --json"},
		{"build", map[string]any{"path": ".", "tags": []string{"app:1", "app:latest"}, "file": "Dockerfile.dev", "build_args": []string{"A=1"}, "no_cache": true, "platform": "linux/arm64", "pull": true, "target": "prod"},
			"build . --tag=app:1 --tag=app:latest --file=Dockerfile.dev --build-arg=A=1 --no-cache --platform=linux/arm64 --pull --target=prod --agent --json"},
		{"run", map[string]any{"image": "alpine"}, "run alpine --agent --json"},
		{"run", map[string]any{"image": "alpine", "command": []string{"echo", "-n", "hi"}, "detach": true, "name": "w", "env": []string{"A=1"}, "publish": []string{"8080:80"}, "volumes": []string{"/d:/d:ro"}, "network": "n", "workdir": "/w", "platform": "linux/amd64", "rm": true},
			"run alpine --detach --name=w --env=A=1 --publish=8080:80 --volume=/d:/d:ro --network=n --workdir=/w --platform=linux/amd64 --rm --agent --json -- echo -n hi"},
		{"exec", map[string]any{"container": "web", "command": []string{"ls", "-la", "/app"}, "env": []string{"A=1"}, "user": "root", "workdir": "/app"},
			"exec web --env=A=1 --user=root --workdir=/app --agent --json -- ls -la /app"},
		{"tag", map[string]any{"source": "app:1", "target": "app:prod"}, "tag app:1 app:prod --agent --json"},
		{"cp", map[string]any{"source": "web:/etc/hosts", "destination": "/tmp/hosts"}, "cp web:/etc/hosts /tmp/hosts --agent --json"},
		{"network_create", map[string]any{"name": "n", "driver": "bridge", "labels": []string{"a=b"}}, "network create n --driver=bridge --label=a=b --agent --json"},
		{"volume_create", map[string]any{"name": "v"}, "volume create v --agent --json"},
		{"compose_up", with(compose, map[string]any{"services": []string{"web", "db"}, "detach": true, "build": true, "wait": true}), "compose up " + cf + " --detach --build --wait web db --agent --json"},
		{"compose_down", compose, "compose down " + cf + " --agent --json"},
		{"compose_down", map[string]any{"volumes": true}, "compose down --volumes --agent --json"},
		{"image_prune", map[string]any{"all": true, "filters": []string{"until=24h"}}, "image prune --all --filter=until=24h --agent --json"},
		{"container_prune", map[string]any{}, "container prune --agent --json"},
		{"volume_prune", map[string]any{"all": true}, "volume prune --all --agent --json"},
		{"network_prune", map[string]any{"filters": []string{"until=1h"}}, "network prune --filter=until=1h --agent --json"},
		{"builder_prune", map[string]any{}, "builder prune --agent --json"},
		{"network_rm", map[string]any{"names": []string{"n"}}, "network rm n --agent --json"},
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
			t.Errorf("%s: not agent JSON (agent flags lost?): %s", tc.tool, text)
			continue
		}
		if got.Argv != tc.want {
			t.Errorf("%s argv\n got %s\nwant %s", tc.tool, got.Argv, tc.want)
		}
	}
}

func TestGuardedReturnsCLIError(t *testing.T) {
	s := connect(t, fakeCLI(t))
	for name, args := range map[string]map[string]any{
		"rm":           {"containers": []string{"web"}, "force": true},
		"rmi":          {"images": []string{"nginx"}},
		"kill":         {"containers": []string{"web"}, "signal": "TERM"},
		"push":         {"image": "app:1"},
		"system_prune": {"all": true, "volumes": true},
		"volume_rm":    {"names": []string{"v"}},
		"compose_rm":   {"stop": true},
	} {
		text, isErr := callText(t, s, name, args)
		if !isErr || !strings.HasPrefix(text, "not_allowed: docker-cli ") {
			t.Errorf("%s: want the CLI's not_allowed error, got isErr=%v %q", name, isErr, text)
		}
	}
}

func TestInputErrors(t *testing.T) {
	s := connect(t, fakeCLI(t))
	cases := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"logs", map[string]any{"container": "--timestamps"}, "-로 시작"},
		{"inspect", map[string]any{"names": []string{"web", "--format={{.Id}}"}}, "-로 시작"},
		{"inspect", map[string]any{"names": []string{}}, "하나 이상"},
		{"tag", map[string]any{"source": "a"}, "required"},
		{"exec", map[string]any{"container": "web"}, "command"},
		{"tag", map[string]any{"source": "a", "target": ""}, "target 값이 필요"},
	}
	for _, tc := range cases {
		text, isErr := callText(t, s, tc.tool, tc.args)
		if !isErr || !strings.Contains(text, tc.want) {
			t.Errorf("%s %v: want input error containing %q, got isErr=%v %q", tc.tool, tc.args, tc.want, isErr, text)
		}
	}
}

func TestErrorExtraFields(t *testing.T) {
	e := &cliError{Code: "docker", Message: "m", Raw: json.RawMessage(`{"code":"docker","message":"m"}`)}
	if e.Error() != "docker: m" {
		t.Errorf("Error() = %q", e.Error())
	}
	e.Raw = json.RawMessage(`{"code":"docker","message":"m","exit_code":1}`)
	if !strings.HasSuffix(e.Error(), `"exit_code":1}`) {
		t.Errorf("extra fields must follow: %q", e.Error())
	}
}
