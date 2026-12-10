// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Delete-shaped tools never invoke apple-cli — apple-cli has no delete
// command (osascript delete and file removal are deliberately not provided),
// so these are always-refused stubs that tell an AI caller a human must do it.
// See CLAUDE.md "MCP 툴 노출 원칙".

// MailDeleteInput is the input for the mail_delete tool (always refused).
type MailDeleteInput struct {
	ID string `json:"id" jsonschema:"message id"`
}

// NotesDeleteInput is the input for the notes_delete tool (always refused).
type NotesDeleteInput struct {
	ID string `json:"id" jsonschema:"note id"`
}

// CalendarEventsDeleteInput is the input for the calendar_events_delete tool (always refused).
type CalendarEventsDeleteInput struct {
	Calendar string `json:"calendar" jsonschema:"calendar name"`
	Title    string `json:"title" jsonschema:"event title"`
}

// DriveDeleteInput is the input for the drive_delete tool (always refused).
type DriveDeleteInput struct {
	Path string `json:"path" jsonschema:"path relative to the iCloud Drive root"`
}

func registerDelete(s *mcp.Server) {
	climcp.RegisterRefusedTool[MailDeleteInput](s, &mcp.Tool{
		Name:        "mail_delete",
		Description: "Delete a mail message (always refused — irreversible, requires a human)",
	}, "mail delete는 지원하지 않습니다: 메일 삭제는 되돌릴 수 없는 작업입니다. Mail 앱에서 사람이 직접 삭제해야 합니다")
	climcp.RegisterRefusedTool[NotesDeleteInput](s, &mcp.Tool{
		Name:        "notes_delete",
		Description: "Delete a note (always refused — irreversible, requires a human)",
	}, "notes delete는 지원하지 않습니다: 메모 삭제는 되돌릴 수 없는 작업입니다. Notes 앱에서 사람이 직접 삭제해야 합니다")
	climcp.RegisterRefusedTool[CalendarEventsDeleteInput](s, &mcp.Tool{
		Name:        "calendar_events_delete",
		Description: "Delete a calendar event (always refused — irreversible, requires a human)",
	}, "calendar events delete는 지원하지 않습니다: 일정 삭제는 되돌릴 수 없는 작업입니다. Calendar 앱에서 사람이 직접 삭제해야 합니다")
	climcp.RegisterRefusedTool[DriveDeleteInput](s, &mcp.Tool{
		Name:        "drive_delete",
		Description: "Delete an iCloud Drive file or folder (always refused — irreversible, requires a human)",
	}, "drive delete는 지원하지 않습니다: iCloud 드라이브 파일 삭제는 되돌릴 수 없는 작업입니다. Finder에서 사람이 직접 삭제해야 합니다")
}
