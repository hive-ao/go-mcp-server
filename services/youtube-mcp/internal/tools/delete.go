// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Delete-shaped tools never invoke youtube-cli or the YouTube API — they are
// registered so an AI caller can discover the operation and always receives a
// clear "a human must do this directly" message. See CLAUDE.md: delete
// functionality is never provided.

// VideoDeleteInput is the input for the video_delete tool (always refused).
type VideoDeleteInput struct {
	ID string `json:"id" jsonschema:"video ID"`
}

// PlaylistDeleteInput is the input for the playlist_delete tool (always refused).
type PlaylistDeleteInput struct {
	ID string `json:"id" jsonschema:"playlist ID"`
}

// PlaylistItemRemoveInput is the input for the playlist_item_remove tool (always refused).
type PlaylistItemRemoveInput struct {
	PlaylistID string `json:"playlist_id" jsonschema:"playlist ID"`
	VideoID    string `json:"video_id" jsonschema:"video ID to remove"`
}

// CommentDeleteInput is the input for the comment_delete tool (always refused).
type CommentDeleteInput struct {
	CommentID string `json:"comment_id" jsonschema:"comment ID"`
}

// CaptionDeleteInput is the input for the caption_delete tool (always refused).
type CaptionDeleteInput struct {
	CaptionID string `json:"caption_id" jsonschema:"caption track ID"`
}

func registerDelete(s *mcp.Server) {
	climcp.RegisterRefusedTool[VideoDeleteInput](s, &mcp.Tool{
		Name:        "video_delete",
		Description: "Delete a video. Always refused: deletion is irreversible, so a human must do it directly.",
	}, "영상 삭제는 AI가 수행하지 않습니다. 되돌릴 수 없으므로 사람이 YouTube Studio(콘텐츠 → 영상 → 삭제)에서 직접 삭제하세요.")

	climcp.RegisterRefusedTool[PlaylistDeleteInput](s, &mcp.Tool{
		Name:        "playlist_delete",
		Description: "Delete a playlist. Always refused: a human must do it directly.",
	}, "재생목록 삭제는 AI가 수행하지 않습니다. 사람이 YouTube Studio(재생목록 → 삭제)에서 직접 삭제하세요.")

	climcp.RegisterRefusedTool[PlaylistItemRemoveInput](s, &mcp.Tool{
		Name:        "playlist_item_remove",
		Description: "Remove a video from a playlist. Always refused: a human must do it directly.",
	}, "재생목록에서 영상 제거는 AI가 수행하지 않습니다. 사람이 YouTube Studio(재생목록 → 해당 영상 → 제거)에서 직접 하세요.")

	climcp.RegisterRefusedTool[CommentDeleteInput](s, &mcp.Tool{
		Name:        "comment_delete",
		Description: "Delete a comment. Always refused: a human must do it directly.",
	}, "댓글 삭제는 AI가 수행하지 않습니다. 사람이 YouTube Studio(댓글)에서 직접 삭제하세요.")

	climcp.RegisterRefusedTool[CaptionDeleteInput](s, &mcp.Tool{
		Name:        "caption_delete",
		Description: "Delete a caption track. Always refused: a human must do it directly.",
	}, "자막 트랙 삭제는 AI가 수행하지 않습니다. 사람이 YouTube Studio(자막)에서 직접 삭제하세요.")
}
