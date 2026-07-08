// @author Seok Kyun. Choi.
// @since 2026-07-08
package climcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
)

// RunWithTempFile writes content to a temporary markdown file, runs bin with
// args followed by the temp file path, and removes the file afterward. It is
// for CLI commands that read a markdown file as their sole positional
// argument (e.g. frontmatter-based create/update commands).
func RunWithTempFile(ctx context.Context, bin string, args []string, content string) (json.RawMessage, error) {
	f, err := os.CreateTemp("", "climcp-*.md")
	if err != nil {
		return nil, fmt.Errorf("임시 파일을 만들 수 없습니다: %w", err)
	}
	defer os.Remove(f.Name())

	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return nil, fmt.Errorf("임시 파일에 쓸 수 없습니다: %w", err)
	}
	if err := f.Close(); err != nil {
		return nil, fmt.Errorf("임시 파일을 닫을 수 없습니다: %w", err)
	}

	return Run(ctx, bin, append(append([]string{}, args...), f.Name()))
}
