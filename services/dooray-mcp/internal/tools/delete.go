// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// Delete-shaped tools never invoke dooray-cli or the Dooray API — they are
// registered so an AI caller can discover the operation and always receives
// a clear "a human must do this directly" message, instead of the tool not
// existing at all. See CLAUDE.md: delete functionality is never provided.

// PostDeleteInput is the input for the post_delete tool (always refused).
type PostDeleteInput struct {
	Project string `json:"project" jsonschema:"Dooray project code"`
	ID      string `json:"id" jsonschema:"task number or post ID"`
}

// PostCommentDeleteInput is the input for the post_comment_delete tool (always refused).
type PostCommentDeleteInput struct {
	Project string `json:"project" jsonschema:"Dooray project code"`
	ID      string `json:"id" jsonschema:"task number or post ID"`
	LogID   string `json:"log_id" jsonschema:"comment (log) ID"`
}

// WikiDeleteInput is the input for the wiki_delete tool (always refused).
type WikiDeleteInput struct {
	PageID string `json:"page_id" jsonschema:"wiki page ID"`
}

// WikiCommentDeleteInput is the input for the wiki_comment_delete tool (always refused).
type WikiCommentDeleteInput struct {
	PageID    string `json:"page_id" jsonschema:"wiki page ID"`
	CommentID string `json:"comment_id" jsonschema:"comment ID"`
}

// TagDeleteInput is the input for the tag_delete tool (always refused).
type TagDeleteInput struct {
	Project string `json:"project" jsonschema:"Dooray project code"`
	TagID   string `json:"tag_id" jsonschema:"tag ID"`
}

// DriveFileDeleteInput is the input for the drive_file_delete tool (always
// refused). Unlike the other refused tools above, dooray-cli has no
// corresponding command at all — the SDK doesn't provide permanent delete,
// so the CLI never had one to begin with. Registered anyway for the same
// reason kafka-mcp's topic_delete is, despite kafka-cli lacking a delete
// command: a delete request is plausible enough to deserve a clear refusal
// rather than the tool not existing.
type DriveFileDeleteInput struct {
	FileID string `json:"file_id" jsonschema:"file ID"`
}

// DriveSharedLinkDeleteInput is the input for the drive_shared_link_delete
// tool (always refused). Same situation as DriveFileDeleteInput above.
type DriveSharedLinkDeleteInput struct {
	FileID string `json:"file_id" jsonschema:"file ID"`
	LinkID string `json:"link_id" jsonschema:"shared link ID"`
}

func registerDelete(s *mcp.Server) {
	climcp.RegisterRefusedTool[PostDeleteInput](s, &mcp.Tool{
		Name:        "post_delete",
		Description: "Delete a Dooray task (always refused — the Dooray API has no delete endpoint for tasks; use post_done instead)",
	}, "post delete는 지원하지 않습니다: Dooray REST API 자체에 업무 삭제 기능이 없습니다. 완료 처리가 필요하면 post_done을 사용하세요")

	climcp.RegisterRefusedTool[PostCommentDeleteInput](s, &mcp.Tool{
		Name:        "post_comment_delete",
		Description: "Delete a comment on a Dooray task (always refused — irreversible, requires a human)",
	}, "post comment delete는 지원하지 않습니다: 댓글 삭제는 되돌릴 수 없는 작업입니다. 사람이 Dooray 웹에서 직접 삭제해야 합니다")

	climcp.RegisterRefusedTool[WikiDeleteInput](s, &mcp.Tool{
		Name:        "wiki_delete",
		Description: "Delete a Dooray wiki page (always refused — irreversible, requires a human)",
	}, "wiki delete는 지원하지 않습니다: 위키 페이지 삭제(본문·첨부파일 포함)는 되돌릴 수 없는 작업입니다. 사람이 Dooray 웹에서 직접 삭제해야 합니다")

	climcp.RegisterRefusedTool[WikiCommentDeleteInput](s, &mcp.Tool{
		Name:        "wiki_comment_delete",
		Description: "Delete a comment on a Dooray wiki page (always refused — irreversible, requires a human)",
	}, "wiki comment delete는 지원하지 않습니다: 댓글 삭제는 되돌릴 수 없는 작업입니다. 사람이 Dooray 웹에서 직접 삭제해야 합니다")

	climcp.RegisterRefusedTool[TagDeleteInput](s, &mcp.Tool{
		Name:        "tag_delete",
		Description: "Delete a Dooray project tag (always refused — the Dooray API has no delete endpoint for tags)",
	}, "tag delete는 지원하지 않습니다: Dooray REST API 자체에 태그 삭제 기능이 없습니다")

	climcp.RegisterRefusedTool[DriveFileDeleteInput](s, &mcp.Tool{
		Name:        "drive_file_delete",
		Description: "Permanently delete a Dooray drive file from the trash (always refused — use drive_file_move with dest_folder_id=\"trash\" to move it to trash instead)",
	}, "drive file delete는 지원하지 않습니다: 파일 영구삭제는 되돌릴 수 없는 작업입니다. 휴지통으로 이동하려면 drive_file_move(dest_folder_id=\"trash\")를 사용하고, 영구삭제는 사람이 Dooray 웹에서 직접 해야 합니다")

	climcp.RegisterRefusedTool[DriveSharedLinkDeleteInput](s, &mcp.Tool{
		Name:        "drive_shared_link_delete",
		Description: "Delete a Dooray drive file's shared link (always refused — requires a human)",
	}, "drive shared-link delete는 지원하지 않습니다: 사람이 Dooray 웹에서 직접 삭제해야 합니다")
}
