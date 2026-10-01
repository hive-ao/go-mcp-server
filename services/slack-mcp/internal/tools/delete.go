// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// Delete-shaped tools never invoke slack-cli or the Slack API — they are
// registered so an AI caller can discover the operation and always
// receives a clear "a human must do this directly" message, instead of the
// tool not existing at all. See CLAUDE.md: delete functionality is never
// provided. go-integrations-sdk/pkg/slack has no delete function to stub
// (same reasoning as kafka-mcp's topic_delete), so this is the only stub.

// MessageDeleteInput is the input for the message_delete tool (always refused).
type MessageDeleteInput struct {
	Channel   string `json:"channel" jsonschema:"channel ID"`
	Timestamp string `json:"timestamp" jsonschema:"timestamp of the message to delete"`
}

func registerDelete(s *mcp.Server) {
	climcp.RegisterRefusedTool[MessageDeleteInput](s, &mcp.Tool{
		Name:        "message_delete",
		Description: "Delete a Slack message (always refused — irreversible, requires a human)",
	}, "message delete는 지원하지 않습니다: 메시지 삭제는 되돌릴 수 없는 작업입니다. Slack 클라이언트에서 사람이 직접 삭제해야 합니다")
}
