// @author Seok Kyun. Choi.
// @since 2026-09-08
package climcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWithNamedFile(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "echo-file-cli")
	// Echoes the last non-flag argument's base name and content back, so the
	// test can assert both the exact file name (unlike RunWithTempFile's
	// fixed "climcp-*.md" name) and that the directory was cleaned up.
	script := `#!/bin/sh
last=""
for arg in "$@"; do
  case "$arg" in
    --agent|--json) ;;
    *) last="$arg" ;;
  esac
done
content=$(cat "$last")
echo "{\"status\":\"success\",\"data\":{\"path\":\"$last\",\"name\":\"$(basename "$last")\",\"content\":\"$content\"}}"
`
	if err := os.WriteFile(binPath, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}

	data, err := RunWithNamedFile(context.Background(), binPath, []string{"drive", "file", "upload"}, "report.pdf", []byte("binary-ish content"))
	if err != nil {
		t.Fatalf("RunWithNamedFile() unexpected error: %v", err)
	}

	var got struct {
		Path    string `json:"path"`
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("failed to unmarshal test result: %v", err)
	}

	if got.Name != "report.pdf" {
		t.Errorf("RunWithNamedFile() file name = %q, want %q", got.Name, "report.pdf")
	}
	if !strings.Contains(got.Content, "binary-ish content") {
		t.Errorf("RunWithNamedFile() content = %q, want it to contain the written content", got.Content)
	}
	if _, err := os.Stat(got.Path); !os.IsNotExist(err) {
		t.Errorf("temp file %s was not removed after RunWithNamedFile()", got.Path)
	}
	if _, err := os.Stat(filepath.Dir(got.Path)); !os.IsNotExist(err) {
		t.Errorf("temp dir %s was not removed after RunWithNamedFile()", filepath.Dir(got.Path))
	}
}
