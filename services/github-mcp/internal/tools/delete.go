// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// Refused tools never invoke github-cli — they are registered so an AI
// caller can discover the operation and always receives a clear "a human
// must do this directly" message, instead of the tool not existing at all.
// github-cli's own repo/label delete commands already refuse to run (see
// go-platform-cli/cli/github/docs/design.md), but per this repo's CLAUDE.md policy the
// MCP layer registers its own refusal independent of the CLI's behavior.

// RepoDeleteInput is the input for the repo_delete tool (always refused).
type RepoDeleteInput struct {
	Repo string `json:"repo,omitempty" jsonschema:"repository (owner/repo) github-cli would target"`
}

// LabelDeleteInput is the input for the label_delete tool (always refused).
type LabelDeleteInput struct {
	Repo string `json:"repo,omitempty" jsonschema:"repository (owner/repo) github-cli would target"`
	Name string `json:"name,omitempty" jsonschema:"label name github-cli would delete"`
}

// VariableDeleteInput is the input for the variable_delete tool (always refused).
type VariableDeleteInput struct {
	Repo string `json:"repo,omitempty" jsonschema:"repository (owner/repo) github-cli would target"`
	Name string `json:"name,omitempty" jsonschema:"Actions variable name github-cli would delete"`
}

func registerDelete(s *mcp.Server) {
	climcp.RegisterRefusedTool[RepoDeleteInput](s, &mcp.Tool{
		Name:        "repo_delete",
		Description: "Delete a GitHub repository (always refused — irreversible, requires a human)",
	}, "repo_delete는 지원하지 않습니다: 저장소·이슈·PR·Actions·Release가 전부 사라지는 되돌릴 수 없는 작업입니다. GitHub 웹 UI에서 해당 저장소의 Settings > Danger Zone > Delete this repository로 사람이 직접 삭제해야 합니다")

	climcp.RegisterRefusedTool[LabelDeleteInput](s, &mcp.Tool{
		Name:        "label_delete",
		Description: "Delete a GitHub label (always refused — irreversible, requires a human)",
	}, "label_delete는 지원하지 않습니다: 그 라벨이 붙어 있던 모든 이슈·PR 연결이 되돌릴 수 없이 사라지는 작업입니다. GitHub 웹 UI의 Issues > Labels에서 사람이 직접 삭제해야 합니다")

	climcp.RegisterRefusedTool[VariableDeleteInput](s, &mcp.Tool{
		Name:        "variable_delete",
		Description: "Delete a GitHub Actions repository variable (always refused — requires a human)",
	}, "variable_delete는 지원하지 않습니다: 그 변수를 쓰는 워크플로가 다음 실행부터 값을 잃습니다. GitHub 저장소의 Settings > Secrets and variables > Actions > Variables에서 사람이 직접 삭제해야 합니다")
}
