// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Delete-shaped tools never invoke m365-cli or Microsoft Graph. m365-cli has
// no delete command (and its api command refuses DELETE), so these stubs make
// the operation discoverable and always answer with where a person can do it.

// DeleteInput is the input of every always-refused delete tool.
type DeleteInput struct {
	ID string `json:"id" jsonschema:"ID of the item to delete"`
}

func registerDelete(s *mcp.Server) {
	refuse := func(name, what, where string) {
		climcp.RegisterRefusedTool[DeleteInput](s, &mcp.Tool{
			Name:        name,
			Description: "Delete " + what + " (always refused — irreversible, requires a human)",
		}, name+"은(는) 지원하지 않습니다: "+what+" 삭제는 되돌릴 수 없는 작업입니다. "+where+"에서 사람이 직접 삭제해야 합니다")
	}
	refuse("mail_delete", "a mail message or folder", "Outlook")
	refuse("calendar_event_delete", "a calendar event", "Outlook 캘린더")
	refuse("todo_task_delete", "a To Do task or list", "Microsoft To Do")
	refuse("drive_delete", "a OneDrive file or folder", "OneDrive")
	refuse("onenote_delete", "a OneNote notebook, section or page", "OneNote")
}
