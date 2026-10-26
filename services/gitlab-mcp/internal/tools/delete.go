// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// Delete-shaped tools never invoke gitlab-cli or the GitLab API — they are
// registered so an AI caller can discover the operation and always receives
// a clear "a human must do this directly" message, instead of the tool not
// existing at all. See CLAUDE.md: delete functionality is never provided.

// ProjectDeleteInput is the input for the project_delete tool (always refused).
type ProjectDeleteInput struct {
	Project string `json:"project" jsonschema:"GitLab project path (group/project)"`
}

// GroupDeleteInput is the input for the group_delete tool (always refused).
type GroupDeleteInput struct {
	Group string `json:"group" jsonschema:"GitLab group path"`
}

// MRDeleteInput is the input for the mr_delete tool (always refused).
type MRDeleteInput struct {
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project)"`
	IID     int    `json:"iid" jsonschema:"merge request IID"`
}

// CommentDeleteInput is the input for the comment_delete tool (always refused).
type CommentDeleteInput struct {
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project)"`
	MRIID   int    `json:"mr_iid" jsonschema:"merge request IID"`
	NoteID  int    `json:"note_id" jsonschema:"comment (note) ID"`
}

// DiscussionDeleteInput is the input for the discussion_delete tool (always refused).
type DiscussionDeleteInput struct {
	Project      string `json:"project,omitempty" jsonschema:"GitLab project path (group/project)"`
	MRIID        int    `json:"mr_iid" jsonschema:"merge request IID"`
	DiscussionID string `json:"discussion_id" jsonschema:"discussion ID"`
}

// LabelDeleteInput is the input for the label_delete tool (always refused).
type LabelDeleteInput struct {
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project)"`
	Group   string `json:"group,omitempty" jsonschema:"GitLab group path"`
	Name    string `json:"name" jsonschema:"label name"`
}

// ScheduleDeleteInput is the input for the pipeline_schedule_delete tool (always refused).
type ScheduleDeleteInput struct {
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project)"`
	ID      int    `json:"id" jsonschema:"pipeline schedule ID"`
}

// ProjectVariableDeleteInput is the input for the project_variable_delete tool (always refused).
type ProjectVariableDeleteInput struct {
	Project string `json:"project" jsonschema:"GitLab project path (group/project)"`
	Key     string `json:"key" jsonschema:"variable key"`
}

// ProjectTriggerDeleteInput is the input for the project_trigger_delete tool (always refused).
type ProjectTriggerDeleteInput struct {
	Project string `json:"project" jsonschema:"GitLab project path (group/project)"`
	ID      int    `json:"id,omitempty" jsonschema:"trigger ID"`
}

func registerDelete(s *mcp.Server) {
	climcp.RegisterRefusedTool[ProjectDeleteInput](s, &mcp.Tool{
		Name:        "project_delete",
		Description: "Delete a GitLab project (always refused — irreversible, requires a human)",
	}, "project delete는 지원하지 않습니다: 저장소·이슈·위키·CI 설정이 전부 사라지는 되돌릴 수 없는 작업입니다. GitLab 웹 UI의 Settings > General > Advanced > Delete project에서 사람이 직접 삭제해야 합니다")

	climcp.RegisterRefusedTool[GroupDeleteInput](s, &mcp.Tool{
		Name:        "group_delete",
		Description: "Delete a GitLab group (always refused — irreversible, requires a human)",
	}, "group delete는 지원하지 않습니다: 그룹에 속한 모든 프로젝트·하위 그룹이 함께 사라지는 되돌릴 수 없는 작업입니다. GitLab 웹 UI의 Settings > General > Advanced > Remove group에서 사람이 직접 삭제해야 합니다")

	climcp.RegisterRefusedTool[MRDeleteInput](s, &mcp.Tool{
		Name:        "mr_delete",
		Description: "Delete a GitLab merge request (always refused — use mr_close instead)",
	}, "mr delete는 지원하지 않습니다: MR 삭제는 되돌릴 수 없는 작업입니다. mr_close로 닫으면 언제든 다시 열 수 있습니다 — 정말 삭제가 필요하면 사람이 GitLab 웹 UI에서 직접 삭제해야 합니다")

	climcp.RegisterRefusedTool[CommentDeleteInput](s, &mcp.Tool{
		Name:        "comment_delete",
		Description: "Delete a comment on a GitLab merge request (always refused — irreversible, requires a human)",
	}, "comment delete는 지원하지 않습니다: 댓글 삭제는 되돌릴 수 없는 작업입니다. 사람이 GitLab 웹 UI에서 직접 삭제해야 합니다")

	climcp.RegisterRefusedTool[DiscussionDeleteInput](s, &mcp.Tool{
		Name:        "discussion_delete",
		Description: "Delete an inline code-review discussion on a GitLab merge request (always refused — irreversible, requires a human)",
	}, "discussion delete는 지원하지 않습니다: 코드리뷰 댓글 삭제는 되돌릴 수 없는 작업입니다. 사람이 GitLab 웹 UI에서 직접 삭제해야 합니다")

	climcp.RegisterRefusedTool[LabelDeleteInput](s, &mcp.Tool{
		Name:        "label_delete",
		Description: "Delete a GitLab label (always refused — irreversible, requires a human)",
	}, "label delete는 지원하지 않습니다: 라벨을 삭제하면 그 라벨이 붙어 있던 모든 이슈·MR에서 연결이 되돌릴 수 없이 사라집니다. GitLab 웹 UI에서 사람이 직접 삭제해야 합니다")

	climcp.RegisterRefusedTool[ScheduleDeleteInput](s, &mcp.Tool{
		Name:        "pipeline_schedule_delete",
		Description: "Delete a GitLab pipeline schedule (always refused — requires a human; use pipeline_schedule_update with active=false to stop it)",
	}, "pipeline schedule delete는 지원하지 않습니다: 스케줄 삭제는 지원하지 않는 작업입니다. 멈추기만 하면 되면 pipeline_schedule_update로 active=false를 주세요 — 정말 지워야 하면 사람이 GitLab 프로젝트 > Build > Pipeline schedules에서 직접 삭제해야 합니다")

	climcp.RegisterRefusedTool[ProjectVariableDeleteInput](s, &mcp.Tool{
		Name:        "project_variable_delete",
		Description: "Delete a GitLab project CI/CD variable (always refused — irreversible, requires a human)",
	}, "project variable delete는 지원하지 않습니다: 변수 삭제는 지원하지 않는 작업입니다. 사람이 GitLab 프로젝트 > Settings > CI/CD > Variables에서 직접 삭제해야 합니다")

	climcp.RegisterRefusedTool[ProjectTriggerDeleteInput](s, &mcp.Tool{
		Name:        "project_trigger_delete",
		Description: "Delete a GitLab pipeline trigger token (always refused — irreversible, requires a human)",
	}, "project trigger delete는 지원하지 않습니다: 트리거 토큰 삭제는 지원하지 않는 작업입니다. 사람이 GitLab 프로젝트 > Settings > CI/CD > Pipeline trigger tokens에서 직접 삭제해야 합니다")
}
