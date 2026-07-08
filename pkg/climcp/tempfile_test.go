// @author Seok Kyun. Choi.
// @since 2026-07-08
package climcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWithTempFile(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "echo-file-cli")
	// Echoes the last non-flag argument (the temp file path) back as the
	// "data" field, and captures its content so the test can assert the file
	// was written and cleaned up. Mimics Cobra/pflag, which parses flags
	// regardless of position, so RunWithTempFile may place the path before
	// the "--agent" "--json" flags Run appends.
	script := `#!/bin/sh
last=""
for arg in "$@"; do
  case "$arg" in
    --agent|--json) ;;
    *) last="$arg" ;;
  esac
done
content=$(cat "$last" | tr '\n' ' ')
echo "{\"status\":\"success\",\"data\":{\"path\":\"$last\",\"content\":\"$content\"}}"
`
	if err := os.WriteFile(binPath, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}

	var capturedPath string
	data, err := RunWithTempFile(context.Background(), binPath, []string{"post", "create"}, "---\ntitle: hello\n---\nbody")
	if err != nil {
		t.Fatalf("RunWithTempFile() unexpected error: %v", err)
	}
	if !strings.Contains(string(data), "hello") {
		t.Errorf("RunWithTempFile() data = %s, want content containing markdown body", data)
	}

	// Extract the temp path the fake CLI reported to verify cleanup below.
	type result struct {
		Path string `json:"path"`
	}
	var got result
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("failed to unmarshal test result: %v", err)
	}
	capturedPath = got.Path

	if _, err := os.Stat(capturedPath); !os.IsNotExist(err) {
		t.Errorf("temp file %s was not removed after RunWithTempFile()", capturedPath)
	}
}
