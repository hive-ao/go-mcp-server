// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// CalendarNoInput is the input for calendar_list.
type CalendarNoInput struct{ climcp.ProfileInput }

// CalendarEventListInput is the input for calendar_event_list.
type CalendarEventListInput struct {
	climcp.ProfileInput
	Calendar    string `json:"calendar,omitempty" jsonschema:"calendar ID (default primary)"`
	From        string `json:"from,omitempty" jsonschema:"events after this time (RFC 3339, default now)"`
	To          string `json:"to,omitempty" jsonschema:"events before this time (RFC 3339)"`
	Query       string `json:"query,omitempty" jsonschema:"text search"`
	Max         int    `json:"max,omitempty" jsonschema:"max events (default 25)"`
	OrderBy     string `json:"order_by,omitempty" jsonschema:"startTime (default) | updated (with no_expand)"`
	NoExpand    bool   `json:"no_expand,omitempty" jsonschema:"do not expand recurring events"`
	ShowDeleted bool   `json:"show_deleted,omitempty" jsonschema:"include cancelled events"`
	PageToken   string `json:"page_token,omitempty" jsonschema:"nextPageToken of the previous result"`
}

// CalendarEventInput addresses one event.
type CalendarEventInput struct {
	climcp.ProfileInput
	ID       string `json:"id" jsonschema:"event ID"`
	Calendar string `json:"calendar,omitempty" jsonschema:"calendar ID (default primary)"`
}

// CalendarEventFields are the fields shared by create and update.
type CalendarEventFields struct {
	Calendar    string   `json:"calendar,omitempty" jsonschema:"calendar ID (default primary)"`
	Notify      string   `json:"notify,omitempty" jsonschema:"email attendees: none (default) | all | externalOnly — anything but none is blocked by default"`
	Summary     string   `json:"summary,omitempty" jsonschema:"title"`
	Description string   `json:"description,omitempty" jsonschema:"description"`
	Location    string   `json:"location,omitempty" jsonschema:"location"`
	Start       string   `json:"start,omitempty" jsonschema:"start (RFC 3339, or YYYY-MM-DD for all-day)"`
	End         string   `json:"end,omitempty" jsonschema:"end (RFC 3339, or YYYY-MM-DD, exclusive for all-day)"`
	Timezone    string   `json:"timezone,omitempty" jsonschema:"time zone name, e.g. Asia/Seoul (needed for recurring events)"`
	Attendees   []string `json:"attendees,omitempty" jsonschema:"attendee emails (on update this replaces the whole list)"`
	Recurrence  []string `json:"recurrence,omitempty" jsonschema:"recurrence rules, e.g. RRULE:FREQ=WEEKLY;COUNT=4"`
}

func (f CalendarEventFields) args(args []string) []string {
	args = appendString(args, "--calendar", f.Calendar)
	args = appendString(args, "--notify", f.Notify)
	args = appendString(args, "--summary", f.Summary)
	args = appendString(args, "--description", f.Description)
	args = appendString(args, "--location", f.Location)
	args = appendString(args, "--start", f.Start)
	args = appendString(args, "--end", f.End)
	args = appendString(args, "--timezone", f.Timezone)
	args = appendEach(args, "--attendee", f.Attendees)
	return appendEach(args, "--recurrence", f.Recurrence)
}

// CalendarEventCreateInput is the input for calendar_event_create.
type CalendarEventCreateInput struct {
	climcp.ProfileInput
	CalendarEventFields
	Meet bool `json:"meet,omitempty" jsonschema:"attach a Google Meet link"`
}

// CalendarEventUpdateInput is the input for calendar_event_update.
type CalendarEventUpdateInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"event ID"`
	CalendarEventFields
	AddAttendees []string `json:"add_attendees,omitempty" jsonschema:"attendees to add (existing ones stay)"`
}

// CalendarQuickInput is the input for calendar_event_quick.
type CalendarQuickInput struct {
	climcp.ProfileInput
	Text     string `json:"text" jsonschema:"free text such as \"lunch tomorrow at noon\""`
	Calendar string `json:"calendar,omitempty" jsonschema:"calendar ID (default primary)"`
	Notify   string `json:"notify,omitempty" jsonschema:"none (default) | all | externalOnly"`
}

// CalendarRespondInput is the input for calendar_event_respond.
type CalendarRespondInput struct {
	CalendarEventInput
	Status    string `json:"status" jsonschema:"accepted | declined | tentative"`
	Comment   string `json:"comment,omitempty" jsonschema:"note attached to the response"`
	SelfEmail string `json:"self_email,omitempty" jsonschema:"my address, only when the event does not mark me as self"`
	Notify    string `json:"notify,omitempty" jsonschema:"none (default) | all | externalOnly"`
}

// CalendarFreeBusyInput is the input for calendar_freebusy.
type CalendarFreeBusyInput struct {
	climcp.ProfileInput
	From      string   `json:"from" jsonschema:"start (RFC 3339)"`
	To        string   `json:"to" jsonschema:"end (RFC 3339)"`
	Calendars []string `json:"calendars,omitempty" jsonschema:"calendar IDs (default primary)"`
}

func registerCalendar(s *mcp.Server, bin string) {
	reg(s, bin, "calendar_list", "List my calendars", func(CalendarNoInput) []string { return []string{"calendar", "list"} })

	reg(s, bin, "calendar_event_list", "List events (recurring events are expanded, ordered by start)", func(in CalendarEventListInput) []string {
		args := appendString([]string{"calendar", "event", "list"}, "--calendar", in.Calendar)
		args = appendString(args, "--from", in.From)
		args = appendString(args, "--to", in.To)
		args = appendString(args, "--query", in.Query)
		args = appendInt(args, "--max", in.Max)
		args = appendString(args, "--order-by", in.OrderBy)
		args = appendBool(args, "--no-expand", in.NoExpand)
		args = appendBool(args, "--show-deleted", in.ShowDeleted)
		return appendString(args, "--page-token", in.PageToken)
	})
	reg(s, bin, "calendar_event_view", "Show one event", func(in CalendarEventInput) []string {
		return appendString([]string{"calendar", "event", "view", in.ID}, "--calendar", in.Calendar)
	})
	reg(s, bin, "calendar_event_create", "Create an event (attendees are not emailed unless notify is set)."+" notify other than none is blocked by default.", func(in CalendarEventCreateInput) []string {
		return appendBool(in.args([]string{"calendar", "event", "create"}), "--meet", in.Meet)
	})
	reg(s, bin, "calendar_event_quick", "Create an event from free text such as \"lunch tomorrow at noon\". notify other than none is blocked by default.", func(in CalendarQuickInput) []string {
		args := appendString([]string{"calendar", "event", "quick", in.Text}, "--calendar", in.Calendar)
		return appendString(args, "--notify", in.Notify)
	})
	reg(s, bin, "calendar_event_update", "Change only the given fields of an event. notify other than none is blocked by default.", func(in CalendarEventUpdateInput) []string {
		args := in.args([]string{"calendar", "event", "update", in.ID})
		return appendEach(args, "--add-attendee", in.AddAttendees)
	})
	reg(s, bin, "calendar_event_respond", "Change my attendance response (accepted, declined, tentative). notify other than none is blocked by default.", func(in CalendarRespondInput) []string {
		args := appendString([]string{"calendar", "event", "respond", in.ID}, "--calendar", in.Calendar)
		args = appendString(args, "--status", in.Status)
		args = appendString(args, "--comment", in.Comment)
		args = appendString(args, "--self-email", in.SelfEmail)
		return appendString(args, "--notify", in.Notify)
	})
	reg(s, bin, "calendar_event_delete", "Delete an event (attendees may see it as cancelled)."+blocked, func(in CalendarEventInput) []string {
		return appendString([]string{"calendar", "event", "delete", in.ID}, "--calendar", in.Calendar)
	})
	reg(s, bin, "calendar_freebusy", "Busy time ranges of one or more calendars", func(in CalendarFreeBusyInput) []string {
		args := appendString([]string{"calendar", "freebusy"}, "--from", in.From)
		args = appendString(args, "--to", in.To)
		return appendEach(args, "--calendar", in.Calendars)
	})
}
