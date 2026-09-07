// @author Seok Kyun. Choi.
// @since 2026-09-08
package climcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRunWithOutputFile(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "download-cli")
	// Writes fixed content to the path following "--output", mimicking
	// dooray-cli's `drive file download <file-id> --output <path>`, and
	// reports metadata-only JSON on stdout (no file content in the envelope).
	script := `#!/bin/sh
out=""
prev=""
for arg in "$@"; do
  if [ "$prev" = "--output" ]; then
    out="$arg"
  fi
  prev="$arg"
done
printf 'downloaded-bytes' > "$out"
echo "{\"status\":\"success\",\"data\":{\"fileId\":\"f1\",\"bytes\":16,\"outputPath\":\"$out\"}}"
`
	if err := os.WriteFile(binPath, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}

	meta, content, err := RunWithOutputFile(context.Background(), binPath, []string{"drive", "file", "download", "f1"})
	if err != nil {
		t.Fatalf("RunWithOutputFile() unexpected error: %v", err)
	}
	if string(content) != "downloaded-bytes" {
		t.Errorf("RunWithOutputFile() content = %q, want %q", content, "downloaded-bytes")
	}

	var got struct {
		FileID     string `json:"fileId"`
		OutputPath string `json:"outputPath"`
	}
	if err := json.Unmarshal(meta, &got); err != nil {
		t.Fatalf("failed to unmarshal meta: %v", err)
	}
	if got.FileID != "f1" {
		t.Errorf("RunWithOutputFile() meta.fileId = %q, want %q", got.FileID, "f1")
	}

	if _, err := os.Stat(got.OutputPath); !os.IsNotExist(err) {
		t.Errorf("output file %s was not removed after RunWithOutputFile()", got.OutputPath)
	}
	if _, err := os.Stat(filepath.Dir(got.OutputPath)); !os.IsNotExist(err) {
		t.Errorf("temp dir %s was not removed after RunWithOutputFile()", filepath.Dir(got.OutputPath))
	}
}
