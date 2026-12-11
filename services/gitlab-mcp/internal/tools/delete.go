// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"strconv"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Delete-shaped tools never invoke gitlab-cli or the GitLab API — they are
// registered so an AI caller can discover the operation and always receives
// a clear "a human must do this directly" message, instead of the tool not
// existing at all. See CLAUDE.md: delete functionality is never provided.

// ProjectDeleteInput is the input for the project_delete tool (always refused).
type ProjectDeleteInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"GitLab project path (group/project)"`
}

// GroupDeleteInput is the input for the group_delete tool (always refused).
type GroupDeleteInput struct {
	climcp.ProfileInput
	Group string `json:"group" jsonschema:"GitLab group path"`
}

// MRDeleteInput is the input for the mr_delete tool (always refused).
type MRDeleteInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project)"`
	IID     int    `json:"iid" jsonschema:"merge request IID"`
}

// CommentDeleteInput is the input for the comment_delete tool.
type CommentDeleteInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project)"`
	MRIID   int    `json:"mr_iid" jsonschema:"merge request IID"`
	NoteID  int    `json:"note_id" jsonschema:"comment (note) ID"`
}

// IssueCommentDeleteInput is the input for the issue_comment_delete tool.
type IssueCommentDeleteInput struct {
	climcp.ProfileInput
	Project  string `json:"project,omitempty" jsonschema:"GitLab project path (group/project)"`
	IssueIID int    `json:"issue_iid" jsonschema:"issue IID"`
	NoteID   int    `json:"note_id" jsonschema:"comment (note) ID"`
}

// DiscussionDeleteInput is the input for the discussion_delete tool.
type DiscussionDeleteInput struct {
	climcp.ProfileInput
	Project      string `json:"project,omitempty" jsonschema:"GitLab project path (group/project)"`
	MRIID        int    `json:"mr_iid" jsonschema:"merge request IID"`
	DiscussionID string `json:"discussion_id" jsonschema:"discussion ID"`
	NoteID       int    `json:"note_id" jsonschema:"note ID inside the discussion to delete"`
}

// LabelDeleteInput is the input for the label_delete tool (always refused).
type LabelDeleteInput struct {
	climcp.ProfileInput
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

const closedNote = " — closed by default: runs only if a person allowed it in ~/.config/hive-cli/allow.yaml (never edit that file yourself; relay the refusal to the user)"

func registerDelete(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_delete",
		Description: "Delete a GitLab project with its repository, issues, wiki and CI settings (irreversible)" + closedNote,
	}, bin, func(in ProjectDeleteInput) []string {
		return []string{"project", "delete", in.Project}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "group_delete",
		Description: "Delete a GitLab group with every project and subgroup in it (irreversible)" + closedNote,
	}, bin, func(in GroupDeleteInput) []string {
		return []string{"group", "delete", in.Group}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "mr_delete",
		Description: "Delete a merge request (irreversible — mr_close is usually enough and can be reopened)" + closedNote,
	}, bin, func(in MRDeleteInput) []string {
		return appendStr([]string{"mr", "delete", strconv.Itoa(in.IID)}, "--project", in.Project)
	})

	// 위치 인자는 `--` 뒤로 보내 "-"로 시작하는 값이 플래그로 읽히지 않게 한다.
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "comment_delete",
		Description: "Delete a comment on a GitLab merge request (irreversible)" + closedNote,
	}, bin, func(in CommentDeleteInput) []string {
		args := appendStr([]string{"comment", "delete"}, "--project", in.Project)
		return append(args, "--", strconv.Itoa(in.MRIID), strconv.Itoa(in.NoteID))
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "issue_comment_delete",
		Description: "Delete a comment on a GitLab issue (irreversible)" + closedNote,
	}, bin, func(in IssueCommentDeleteInput) []string {
		args := appendStr([]string{"issue", "comment", "delete"}, "--project", in.Project)
		return append(args, "--", strconv.Itoa(in.IssueIID), strconv.Itoa(in.NoteID))
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "discussion_delete",
		Description: "Delete one note of an inline code-review discussion on a GitLab merge request (irreversible)" + closedNote,
	}, bin, func(in DiscussionDeleteInput) []string {
		args := appendStr([]string{"discussion", "delete"}, "--project", in.Project)
		return append(args, "--", strconv.Itoa(in.MRIID), in.DiscussionID, strconv.Itoa(in.NoteID))
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "label_delete",
		Description: "Delete a project label (project) or group label (group); its links on every issue/MR are lost (irreversible)" + closedNote,
	}, bin, func(in LabelDeleteInput) []string {
		args := appendStr([]string{"label", "delete", in.Name}, "--project", in.Project)
		return appendStr(args, "--group", in.Group)
	})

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
