// @author Seok Kyun. Choi.
// @since 2026-07-08
package climcp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveBinary(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "gitlab-cli")
	if err := os.WriteFile(binPath, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("failed to write fake binary: %v", err)
	}

	t.Run("env override takes precedence", func(t *testing.T) {
		t.Setenv("GITLAB_MCP_CLI_BIN", binPath)

		got, err := ResolveBinary("gitlab-cli-does-not-exist", "GITLAB_MCP_CLI_BIN")
		if err != nil {
			t.Fatalf("ResolveBinary() unexpected error: %v", err)
		}
		if got != binPath {
			t.Errorf("ResolveBinary() = %q, want %q", got, binPath)
		}
	})

	t.Run("missing binary and unset env returns a helpful error", func(t *testing.T) {
		t.Setenv("GITLAB_MCP_CLI_BIN", "")
		t.Setenv("PATH", dir) // does not contain "definitely-missing-cli"

		_, err := ResolveBinary("definitely-missing-cli", "GITLAB_MCP_CLI_BIN")
		if err == nil {
			t.Fatal("ResolveBinary() error = nil, want error")
		}
	})

	t.Run("PATH lookup finds an installed binary", func(t *testing.T) {
		t.Setenv("GITLAB_MCP_CLI_BIN", "")
		t.Setenv("PATH", dir)

		got, err := ResolveBinary("gitlab-cli", "GITLAB_MCP_CLI_BIN")
		if err != nil {
			t.Fatalf("ResolveBinary() unexpected error: %v", err)
		}
		if got != binPath {
			t.Errorf("ResolveBinary() = %q, want %q", got, binPath)
		}
	})
}
