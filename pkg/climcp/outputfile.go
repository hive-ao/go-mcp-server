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

// RunWithOutputFile appends "--output <tempfile>" to args, runs bin, then
// reads the file the CLI wrote back into memory and removes it. It is for
// CLI commands that save their result to a local path rather than returning
// content in the --agent JSON envelope — e.g. dooray-cli's `drive file
// download`, whose envelope only carries metadata (file ID, byte count).
func RunWithOutputFile(ctx context.Context, bin string, args []string) (json.RawMessage, []byte, error) {
	dir, err := os.MkdirTemp("", "climcp-")
	if err != nil {
		return nil, nil, fmt.Errorf("임시 디렉터리를 만들 수 없습니다: %w", err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "output")
	data, err := Run(ctx, bin, append(append([]string{}, args...), "--output", path))
	if err != nil {
		return nil, nil, err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("CLI가 저장한 파일을 읽을 수 없습니다: %w", err)
	}
	return data, content, nil
}
