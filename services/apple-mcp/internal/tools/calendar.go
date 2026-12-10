// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// CalendarListInput is the input for the calendar_list tool.
type CalendarListInput struct{}

// CalendarEventsListInput is the input for the calendar_events_list tool.
type CalendarEventsListInput struct {
	Calendar string `json:"calendar,omitempty" jsonschema:"calendar name (omit for all)"`
	From     string `json:"from,omitempty" jsonschema:"start, RFC3339 or YYYY-MM-DD (default now)"`
	To       string `json:"to,omitempty" jsonschema:"end, RFC3339 or YYYY-MM-DD (default 7 days later)"`
	Limit    int    `json:"limit,omitempty" jsonschema:"max events (1-500, default 100)"`
}

// CalendarEventsCreateInput is the input for the calendar_events_create tool.
type CalendarEventsCreateInput struct {
	Calendar string `json:"calendar" jsonschema:"calendar name (see calendar_list)"`
	Title    string `json:"title" jsonschema:"event title"`
	Start    string `json:"start" jsonschema:"start, RFC3339 or YYYY-MM-DD"`
	End      string `json:"end,omitempty" jsonschema:"end (default start +1 hour, +1 day when all_day)"`
	Location string `json:"location,omitempty" jsonschema:"location"`
	Notes    string `json:"notes,omitempty" jsonschema:"notes"`
	AllDay   bool   `json:"all_day,omitempty" jsonschema:"all-day event"`
}

func registerCalendar(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "calendar_list",
		Description: "List the Calendar app's calendars with writable flag and id (macOS only; the first use shows a macOS permission dialog)",
	}, bin, func(in CalendarListInput) []string {
		return []string{"calendar", "list"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "calendar_events_list",
		Description: "List events starting within a period, ordered by start time (default: the next 7 days)",
	}, bin, func(in CalendarEventsListInput) []string {
		args := []string{"calendar", "events", "list"}
		args = appendString(args, "--calendar", in.Calendar)
		args = appendString(args, "--from", in.From)
		args = appendString(args, "--to", in.To)
		return appendInt(args, "--limit", in.Limit)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "calendar_events_create",
		Description: "Create a calendar event (there is no event delete — events are removed by a human in the Calendar app)",
	}, bin, func(in CalendarEventsCreateInput) []string {
		args := []string{"calendar", "events", "create", "--calendar", in.Calendar, "--title", in.Title, "--start", in.Start}
		args = appendString(args, "--end", in.End)
		args = appendString(args, "--location", in.Location)
		args = appendString(args, "--notes", in.Notes)
		return appendBool(args, "--all-day", in.AllDay)
	})
}
