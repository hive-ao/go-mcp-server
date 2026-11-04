// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// Refused tools never invoke git-cli — they are registered so an AI caller
// can discover the operation and always receives a clear "a human must do
// this directly" message, instead of the tool not existing at all. This
// covers not just literal deletion (CLAUDE.md's delete policy) but any
// bulk-across-many-repos command whose blast radius is irreversible: the
// same protected-branch guard git-cli itself enforces for these commands
// (see go-platform-cli/cli/git/docs/design.md) is mirrored here as a hard refusal rather
// than left to the CLI's per-repo branch check.

// RepoResetHardInput is the input for the repo_reset_hard tool (always refused).
type RepoResetHardInput struct {
	BaseDir string `json:"base_dir,omitempty" jsonschema:"path git-cli would search for git repositories"`
}

// RepoCleanForceInput is the input for the repo_clean_force tool (always refused).
type RepoCleanForceInput struct {
	BaseDir string `json:"base_dir,omitempty" jsonschema:"path git-cli would search for git repositories"`
}

// RepoPushForceInput is the input for the repo_push_force tool (always refused).
type RepoPushForceInput struct {
	BaseDir string `json:"base_dir,omitempty" jsonschema:"path git-cli would search for git repositories"`
}

// RepoPushDeleteInput is the input for the repo_push_delete tool (always refused).
type RepoPushDeleteInput struct {
	BaseDir string `json:"base_dir,omitempty" jsonschema:"path git-cli would search for git repositories"`
}

func registerDelete(s *mcp.Server) {
	climcp.RegisterRefusedTool[RepoResetHardInput](s, &mcp.Tool{
		Name:        "repo_reset_hard",
		Description: "Hard-reset repositories, discarding uncommitted changes (always refused — irreversible, requires a human)",
	}, "repo_reset_hard은 지원하지 않습니다: 커밋되지 않은 변경 사항을 되돌릴 수 없이 지우는 작업입니다. 여러 저장소에 한 번에 실행되는 도구라 실수의 파급력도 큽니다. 정말 필요하면 사람이 해당 저장소에서 직접 git reset --hard를 실행해야 합니다")

	climcp.RegisterRefusedTool[RepoCleanForceInput](s, &mcp.Tool{
		Name:        "repo_clean_force",
		Description: "Force-remove untracked files/directories (always refused — irreversible, requires a human)",
	}, "repo_clean_force는 지원하지 않습니다: 추적되지 않는 파일/디렉토리를 되돌릴 수 없이 삭제하는 작업입니다. 정말 필요하면 사람이 해당 저장소에서 직접 git clean -f를 실행해야 합니다")

	climcp.RegisterRefusedTool[RepoPushForceInput](s, &mcp.Tool{
		Name:        "repo_push_force",
		Description: "Force-push, overwriting remote history (always refused — irreversible, requires a human)",
	}, "repo_push_force는 지원하지 않습니다: 원격 히스토리를 되돌릴 수 없이 덮어쓰는 작업입니다. 정말 필요하면 사람이 해당 저장소에서 직접 git push --force를 실행해야 합니다")

	climcp.RegisterRefusedTool[RepoPushDeleteInput](s, &mcp.Tool{
		Name:        "repo_push_delete",
		Description: "Delete a remote branch (always refused — irreversible, requires a human)",
	}, "repo_push_delete는 지원하지 않습니다: 원격 브랜치를 되돌릴 수 없이 삭제하는 작업입니다. 정말 필요하면 사람이 해당 저장소에서 직접 git push --delete를 실행해야 합니다")
}
