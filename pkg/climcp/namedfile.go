// @author Seok Kyun. Choi.
// @since 2026-09-08
package climcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// RunWithNamedFile writes content to a file named exactly filename inside a
// fresh temp directory, runs bin with args followed by that file's path, and
// removes the directory afterward. Unlike RunWithTempFile (fixed
// "climcp-*.md" name, for CLI commands that only care about content), this
// is for CLI commands that derive meaning from the file's own name — e.g.
// dooray-cli's `drive file upload`, which uses the local file's base name as
// the remote file name.
func RunWithNamedFile(ctx context.Context, bin string, args []string, filename string, content []byte) (json.RawMessage, error) {
	dir, err := os.MkdirTemp("", "climcp-")
	if err != nil {
		return nil, fmt.Errorf("임시 디렉터리를 만들 수 없습니다: %w", err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, filename)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return nil, fmt.Errorf("임시 파일에 쓸 수 없습니다: %w", err)
	}

	return Run(ctx, bin, append(append([]string{}, args...), path))
}
