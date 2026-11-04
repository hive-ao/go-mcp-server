package tools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestIntegration runs the tools against a real docker-cli binary. It is
// skipped unless DOCKER_MCP_CLI_BIN points at one; the daemon-dependent
// parts are skipped when no Docker daemon answers.
func TestIntegration(t *testing.T) {
	bin := os.Getenv("DOCKER_MCP_CLI_BIN")
	if bin == "" {
		t.Skip("DOCKER_MCP_CLI_BIN가 없어 건너뜀")
	}
	// An allow file that does not exist opens nothing.
	t.Setenv("HIVE_CLI_ALLOW_FILE", filepath.Join(t.TempDir(), "allow.yaml"))
	s := connect(t, bin)

	t.Run("rm is closed by default", func(t *testing.T) {
		text, isErr := callText(t, s, "rm", map[string]any{"containers": []string{"docker-mcp-it-none"}, "force": true})
		if !isErr || !strings.HasPrefix(text, "not_allowed: ") {
			t.Fatalf("want not_allowed, got isErr=%v %q", isErr, text)
		}
	})

	text, isErr := callText(t, s, "version", map[string]any{})
	if isErr {
		if strings.HasPrefix(text, "daemon: ") {
			t.Skipf("Docker 데몬 없음: %s", text)
		}
		t.Fatalf("version: %s", text)
	}
	var v struct {
		Server struct{ Version string }
	}
	if err := json.Unmarshal([]byte(text), &v); err != nil || v.Server.Version == "" {
		t.Fatalf("version data = %s (err %v)", text, err)
	}
	t.Logf("docker server %s", v.Server.Version)

	if text, isErr := callText(t, s, "ps", map[string]any{"all": true}); isErr {
		t.Fatalf("ps: %s", text)
	}

	t.Run("run passes the command after -- and stays in agent mode", func(t *testing.T) {
		text, isErr := callText(t, s, "images", map[string]any{"repository": "alpine"})
		if isErr {
			t.Fatalf("images: %s", text)
		}
		if text == "null" || text == "[]" {
			t.Skip("alpine 이미지가 없어 건너뜀")
		}
		text, isErr = callText(t, s, "run", map[string]any{"image": "alpine", "rm": true, "command": []string{"echo", "-n", "hi", "--agent"}})
		if isErr {
			t.Fatalf("run: %s", text)
		}
		var out struct {
			Stdout string `json:"stdout"`
		}
		if err := json.Unmarshal([]byte(text), &out); err != nil || out.Stdout != "hi --agent" {
			t.Fatalf("run data = %s (err %v)", text, err)
		}
	})
}
