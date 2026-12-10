// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"os"
	"os/exec"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// realCommands lists the leaf commands of a real notion-cli by walking its
// `--help` output ("Available Commands:" sections), as "group sub" paths.
func realCommands(t *testing.T, bin string, path []string) []string {
	t.Helper()
	args := append(append([]string{}, path...), "--help")
	out, err := exec.Command(bin, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %s: %v\n%s", bin, strings.Join(args, " "), err, out)
	}
	var subs []string
	inList := false
	for _, line := range strings.Split(string(out), "\n") {
		switch {
		case strings.HasPrefix(line, "Available Commands:"):
			inList = true
		case inList && strings.TrimSpace(line) == "":
			inList = false
		case inList:
			if f := strings.Fields(line); len(f) > 0 && f[0] != "help" && f[0] != "completion" {
				subs = append(subs, f[0])
			}
		}
	}
	if len(subs) == 0 {
		return []string{strings.Join(path, " ")}
	}
	var leaves []string
	for _, s := range subs {
		leaves = append(leaves, realCommands(t, bin, append(append([]string{}, path...), s))...)
	}
	return leaves
}

// 실제 notion-cli를 NOTION_MCP_CLI_BIN으로 주면 그 명령 목록이 cliCommands와 같은지 본다
// (CLI에 명령이 늘면 이 테스트가 도구가 빠졌음을 알린다). 주지 않으면 건너뛴다.
func TestRealCLI_CommandsMatchTheToolMap(t *testing.T) {
	bin := os.Getenv("NOTION_MCP_CLI_BIN")
	if bin == "" {
		t.Skip("NOTION_MCP_CLI_BIN이 없어 실제 notion-cli 명령 목록과 대조하지 않는다")
	}
	got := realCommands(t, bin, nil)
	sort.Strings(got)

	var want []string
	for cmd := range cliCommands {
		want = append(want, cmd)
	}
	sort.Strings(want)

	if !reflect.DeepEqual(got, want) {
		t.Errorf("notion-cli commands differ from cliCommands\n got: %v\nwant: %v", got, want)
	}
}
