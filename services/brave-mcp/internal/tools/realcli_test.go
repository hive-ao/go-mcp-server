// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"os/exec"
	"strings"
	"testing"
)

// realCommands lists the leaf commands of a real brave-cli by walking its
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
