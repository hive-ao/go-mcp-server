// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// CalendarListInput is the input for calendar_list.
type CalendarListInput struct {
	Limit int `json:"limit,omitempty" jsonschema:"max calendars (default 50)"`
}

// CalendarEventsInput is the input for calendar_events.
type CalendarEventsInput struct {
	Calendar string `json:"calendar,omitempty" jsonschema:"calendar ID (default: the default calendar)"`
	From     string `json:"from,omitempty" jsonschema:"range start, RFC 3339 (with to, recurring events are expanded)"`
	To       string `json:"to,omitempty" jsonschema:"range end, RFC 3339"`
	Limit    int    `json:"limit,omitempty" jsonschema:"max events (default 25)"`
}

// EventIDInput is the input for tools that address one event.
type EventIDInput struct {
	ID string `json:"id" jsonschema:"event ID"`
}

// EventCreateInput is the input for calendar_event_create.
type EventCreateInput struct {
	Subject   string   `json:"subject" jsonschema:"event title"`
	Start     string   `json:"start" jsonschema:"start, RFC 3339"`
	End       string   `json:"end" jsonschema:"end, RFC 3339"`
	Body      string   `json:"body,omitempty" jsonschema:"description"`
	HTML      bool     `json:"html,omitempty" jsonschema:"the description is HTML"`
	Location  string   `json:"location,omitempty" jsonschema:"location"`
	Attendees []string `json:"attendees,omitempty" jsonschema:"attendee mail addresses — invitations are sent, so this needs the allow list"`
	Online    bool     `json:"online,omitempty" jsonschema:"create it as a Teams online meeting"`
	AllDay    bool     `json:"all_day,omitempty" jsonschema:"all-day event"`
	Calendar  string   `json:"calendar,omitempty" jsonschema:"calendar ID (default: the default calendar)"`
}

// EventUpdateInput is the input for calendar_event_update.
type EventUpdateInput struct {
	EventIDInput
	Subject  string `json:"subject,omitempty" jsonschema:"new title"`
	Start    string `json:"start,omitempty" jsonschema:"new start, RFC 3339 (give with end)"`
	End      string `json:"end,omitempty" jsonschema:"new end, RFC 3339 (give with start)"`
	Body     string `json:"body,omitempty" jsonschema:"new description"`
	Location string `json:"location,omitempty" jsonschema:"new location"`
}

// EventRespondInput is the input for calendar_event_respond.
type EventRespondInput struct {
	EventIDInput
	Accept    bool   `json:"accept,omitempty" jsonschema:"accept the invitation"`
	Tentative bool   `json:"tentative,omitempty" jsonschema:"answer tentatively"`
	Decline   bool   `json:"decline,omitempty" jsonschema:"decline the invitation"`
	Comment   string `json:"comment,omitempty" jsonschema:"note for the organizer"`
	NoNotify  bool   `json:"no_notify,omitempty" jsonschema:"do not send the response to the organizer"`
}

func registerCalendar(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{Name: "calendar_list", Description: "List calendars"}, bin,
		func(in CalendarListInput) []string {
			return appendInt([]string{"calendar", "list"}, "--limit", in.Limit)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "calendar_events", Description: "List events; with from and to, recurring events are expanded within the range"}, bin,
		func(in CalendarEventsInput) []string {
			args := appendString([]string{"calendar", "events"}, "--calendar", in.Calendar)
			args = appendString(args, "--from", in.From)
			args = appendString(args, "--to", in.To)
			return appendInt(args, "--limit", in.Limit)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "calendar_event_view", Description: "Read one event with its description"}, bin,
		func(in EventIDInput) []string { return []string{"calendar", "event", "view", in.ID} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "calendar_event_create", Description: "Create an event. With attendees the invitations go out and cannot be recalled." + blocked + " Without attendees it is a plain create."}, bin,
		func(in EventCreateInput) []string {
			args := []string{"calendar", "event", "create", "--subject", in.Subject, "--start", in.Start, "--end", in.End}
			args = appendString(args, "--body", in.Body)
			args = appendBool(args, "--html", in.HTML)
			args = appendString(args, "--location", in.Location)
			args = appendEach(args, "--attendee", in.Attendees)
			args = appendBool(args, "--online", in.Online)
			args = appendBool(args, "--all-day", in.AllDay)
			return appendString(args, "--calendar", in.Calendar)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "calendar_event_update", Description: "Change an event (only the fields given); attendees, if any, are notified"}, bin,
		func(in EventUpdateInput) []string {
			args := appendString([]string{"calendar", "event", "update", in.ID}, "--subject", in.Subject)
			args = appendString(args, "--start", in.Start)
			args = appendString(args, "--end", in.End)
			args = appendString(args, "--body", in.Body)
			return appendString(args, "--location", in.Location)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "calendar_event_respond", Description: "Respond to an invitation (accept, tentative or decline). The organizer is told and it cannot be recalled." + blocked}, bin,
		func(in EventRespondInput) []string {
			args := appendBool([]string{"calendar", "event", "respond", in.ID}, "--accept", in.Accept)
			args = appendBool(args, "--tentative", in.Tentative)
			args = appendBool(args, "--decline", in.Decline)
			args = appendString(args, "--comment", in.Comment)
			return appendBool(args, "--no-notify", in.NoNotify)
		})
}
