// @author Seok Kyun. Choi.
// @since 2026-12-23
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// positional ends the flags and appends the positional arguments, so a value
// starting with "-" is never read as a flag.
func positional(args []string, values ...string) []string {
	return append(append(args, "--"), values...)
}

// PageInput pages a list.
type PageInput struct {
	Max       int    `json:"max,omitempty" jsonschema:"max items"`
	PageToken string `json:"page_token,omitempty" jsonschema:"nextPageToken of the previous result"`
}

func (p PageInput) args(args []string) []string {
	args = appendInt(args, "--max", p.Max)
	return appendString(args, "--page-token", p.PageToken)
}

// DocsInput addresses one document.
type DocsInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"document ID"`
}

// DocsCreateInput is the input for docs_create.
type DocsCreateInput struct {
	climcp.ProfileInput
	Title string `json:"title" jsonschema:"title"`
	Text  string `json:"text,omitempty" jsonschema:"first body text"`
}

// DocsAppendInput is the input for docs_append.
type DocsAppendInput struct {
	DocsInput
	Text  string `json:"text" jsonschema:"text to insert; start it with a newline to begin a new line"`
	Tab   string `json:"tab,omitempty" jsonschema:"tab ID (default the first tab)"`
	Index int    `json:"index,omitempty" jsonschema:"position, 1 is the start of the body (default the end)"`
}

// SheetsInput addresses one spreadsheet.
type SheetsInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"spreadsheet ID"`
}

// SheetsCreateInput is the input for sheets_create.
type SheetsCreateInput struct {
	climcp.ProfileInput
	Title  string   `json:"title" jsonschema:"title"`
	Sheets []string `json:"sheets,omitempty" jsonschema:"sheet (tab) names"`
}

// SheetsReadInput is the input for sheets_read.
type SheetsReadInput struct {
	SheetsInput
	Range    string `json:"range" jsonschema:"A1 notation, e.g. Sheet1!A1:C10 or Sheet1"`
	Formulas bool   `json:"formulas,omitempty" jsonschema:"read formulas instead of computed values"`
}

// SheetsValuesInput is the input for sheets_write and sheets_append.
type SheetsValuesInput struct {
	SheetsInput
	Range string  `json:"range" jsonschema:"A1 notation, e.g. Sheet1!A1:C10 or Sheet1"`
	Rows  [][]any `json:"rows" jsonschema:"rows of cell values"`
	Parse bool    `json:"parse,omitempty" jsonschema:"interpret values as typed by a person (formulas, numbers, dates); default stores them as they are"`
}

// SlidesInput addresses one presentation.
type SlidesInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"presentation ID"`
}

// SlidesCreateInput is the input for slides_create.
type SlidesCreateInput struct {
	climcp.ProfileInput
	Title string `json:"title" jsonschema:"title"`
}

// SlidesReplaceInput is the input for slides_replace.
type SlidesReplaceInput struct {
	SlidesInput
	Find      string `json:"find" jsonschema:"text to find"`
	Replace   string `json:"replace" jsonschema:"new text; empty removes the found text"`
	MatchCase bool   `json:"match_case,omitempty" jsonschema:"match case"`
}

// TaskListsInput is the input for tasks_lists.
type TaskListsInput struct {
	climcp.ProfileInput
	PageInput
}

// TasksListInput is the input for tasks_list.
type TasksListInput struct {
	climcp.ProfileInput
	PageInput
	List      string `json:"list,omitempty" jsonschema:"task list ID from tasks_lists (default the primary list)"`
	Completed bool   `json:"completed,omitempty" jsonschema:"include completed tasks"`
}

// TasksAddInput is the input for tasks_add.
type TasksAddInput struct {
	climcp.ProfileInput
	Title string `json:"title" jsonschema:"title"`
	Notes string `json:"notes,omitempty" jsonschema:"notes"`
	Due   string `json:"due,omitempty" jsonschema:"due date YYYY-MM-DD"`
	List  string `json:"list,omitempty" jsonschema:"task list ID (default the primary list)"`
}

// TaskInput addresses one task.
type TaskInput struct {
	climcp.ProfileInput
	ID   string `json:"id" jsonschema:"task ID"`
	List string `json:"list,omitempty" jsonschema:"task list ID (default the primary list)"`
}

// ContactsListInput is the input for contacts_list.
type ContactsListInput struct {
	climcp.ProfileInput
	PageInput
}

// ContactsSearchInput is the input for contacts_search.
type ContactsSearchInput struct {
	climcp.ProfileInput
	Query string `json:"query" jsonschema:"prefix of a name, email or phone number"`
	Max   int    `json:"max,omitempty" jsonschema:"max contacts (30 or fewer, default 10)"`
}

// ContactInput addresses one contact.
type ContactInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"resource name, people/<id>"`
}

// ContactFields are the fields shared by contacts_create and contacts_update.
type ContactFields struct {
	GivenName    string   `json:"given_name,omitempty" jsonschema:"given name"`
	FamilyName   string   `json:"family_name,omitempty" jsonschema:"family name"`
	Emails       []string `json:"emails,omitempty" jsonschema:"email addresses (on update they replace all)"`
	Phones       []string `json:"phones,omitempty" jsonschema:"phone numbers (on update they replace all)"`
	Organization string   `json:"organization,omitempty" jsonschema:"company"`
	Title        string   `json:"title,omitempty" jsonschema:"job title"`
	Note         string   `json:"note,omitempty" jsonschema:"note"`
}

func (f ContactFields) args(args []string) []string {
	args = appendString(args, "--given-name", f.GivenName)
	args = appendString(args, "--family-name", f.FamilyName)
	args = appendEach(args, "--email", f.Emails)
	args = appendEach(args, "--phone", f.Phones)
	args = appendString(args, "--org", f.Organization)
	args = appendString(args, "--title", f.Title)
	return appendString(args, "--note", f.Note)
}

// ContactCreateInput is the input for contacts_create.
type ContactCreateInput struct {
	climcp.ProfileInput
	ContactFields
}

// ContactUpdateInput is the input for contacts_update.
type ContactUpdateInput struct {
	ContactInput
	ContactFields
}

// FormInput addresses one form.
type FormInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"form ID"`
}

// FormResponsesInput is the input for forms_responses.
type FormResponsesInput struct {
	FormInput
	PageInput
}

// FormCreateInput is the input for forms_create.
type FormCreateInput struct {
	climcp.ProfileInput
	Title         string `json:"title" jsonschema:"title respondents see"`
	DocumentTitle string `json:"document_title,omitempty" jsonschema:"file name in Drive"`
	Description   string `json:"description,omitempty" jsonschema:"description"`
}

// MeetCreateInput is the input for meet_create.
type MeetCreateInput struct {
	climcp.ProfileInput
	Access string `json:"access,omitempty" jsonschema:"trusted | restricted | open (open is blocked by default); empty uses the account default"`
}

// MeetViewInput is the input for meet_view.
type MeetViewInput struct {
	climcp.ProfileInput
	Space string `json:"space" jsonschema:"spaces/<id> or the meeting code"`
}

// MeetRecordListInput is the input for meet_record_list.
type MeetRecordListInput struct {
	climcp.ProfileInput
	PageInput
	Filter string `json:"filter,omitempty" jsonschema:"e.g. space.meeting_code=\"abc-mnop-xyz\""`
}

// MeetRecordInput addresses one conference record.
type MeetRecordInput struct {
	climcp.ProfileInput
	Record string `json:"record" jsonschema:"conferenceRecords/<id>"`
}

// MeetParticipantsInput is the input for meet_record_participants.
type MeetParticipantsInput struct {
	MeetRecordInput
	PageInput
}

// SearchConsoleSitesInput is the input for searchconsole_sites.
type SearchConsoleSitesInput struct{ climcp.ProfileInput }

// SearchConsoleQueryInput is the input for searchconsole_query.
type SearchConsoleQueryInput struct {
	climcp.ProfileInput
	PageInput
	Site       string   `json:"site" jsonschema:"site URL from searchconsole_sites, e.g. https://example.com/ or sc-domain:example.com"`
	From       string   `json:"from" jsonschema:"start date YYYY-MM-DD"`
	To         string   `json:"to" jsonschema:"end date YYYY-MM-DD (inclusive)"`
	Dimensions []string `json:"dimensions,omitempty" jsonschema:"query (default), page, country, device, date, searchAppearance"`
	Type       string   `json:"type,omitempty" jsonschema:"web (default) | image | video | news | discover | googleNews"`
}

// AdsAccountsInput is the input for ads_accounts.
type AdsAccountsInput struct {
	climcp.ProfileInput
	Under     string `json:"under,omitempty" jsonschema:"manager account ID: list it and every account below it, with names and currencies"`
	PageToken string `json:"page_token,omitempty" jsonschema:"nextPageToken of the previous result (only with under)"`
}

// AdsAccountInput addresses one Google Ads account.
type AdsAccountInput struct {
	climcp.ProfileInput
	Customer        string `json:"customer_id" jsonschema:"Google Ads account ID from ads_accounts, e.g. 123-456-7890"`
	LoginCustomerID string `json:"login_customer_id,omitempty" jsonschema:"manager account ID, when the account is reached through one"`
	PageToken       string `json:"page_token,omitempty" jsonschema:"nextPageToken of the previous result"`
}

func (in AdsAccountInput) args(args []string) []string {
	args = appendString(args, "--login-customer-id", in.LoginCustomerID)
	return appendString(args, "--page-token", in.PageToken)
}

// AdsReportInput is the input for ads_report.
type AdsReportInput struct {
	AdsAccountInput
	From string `json:"from" jsonschema:"start date YYYY-MM-DD"`
	To   string `json:"to" jsonschema:"end date YYYY-MM-DD (inclusive)"`
	By   string `json:"by,omitempty" jsonschema:"campaign (default) | date | account"`
}

// AdsQueryInput is the input for ads_query.
type AdsQueryInput struct {
	AdsAccountInput
	Query string `json:"query" jsonschema:"GAQL, e.g. SELECT campaign.name, metrics.cost_micros, customer.currency_code FROM campaign WHERE segments.date DURING LAST_7_DAYS"`
}

// registerAds registers the Google Ads tools. All of them only read: changing
// ads spends money, and Google's permission does not split reading from writing.
func registerAds(s *mcp.Server, bin string) {
	reg(s, bin, "ads_accounts", "List the Google Ads accounts I can see (IDs only, unless under names a manager account)", func(in AdsAccountsInput) []string {
		args := appendString([]string{"ads", "accounts"}, "--under", in.Under)
		return appendString(args, "--page-token", in.PageToken)
	})
	reg(s, bin, "ads_campaigns", "List the campaigns of a Google Ads account: status, channel and budget", func(in AdsAccountInput) []string {
		return positional(in.args([]string{"ads", "campaigns"}), in.Customer)
	})
	reg(s, bin, "ads_report", "Google Ads performance over a period: impressions, clicks, cost and conversions", func(in AdsReportInput) []string {
		args := []string{"ads", "report", "--from", in.From, "--to", in.To}
		args = appendString(args, "--by", in.By)
		return positional(in.args(args), in.Customer)
	})
	reg(s, bin, "ads_query", "Run a read-only Google Ads query (GAQL); …Micros fields also come as amounts in the account currency", func(in AdsQueryInput) []string {
		return positional(in.args([]string{"ads", "query"}), in.Customer, in.Query)
	})
}

// regValues registers a tool that writes a grid of values: the rows travel as a
// JSON file, which keeps numbers and booleans as they are. The file path has to
// be the last argument, so the positionals are checked instead of being put
// behind "--".
func regValues(s *mcp.Server, bin, name, desc, command string) {
	mcp.AddTool(s, &mcp.Tool{Name: name, Description: desc, Annotations: annotationsFor(name)},
		func(ctx context.Context, _ *mcp.CallToolRequest, in SheetsValuesInput) (*mcp.CallToolResult, any, error) {
			if in.ID == "" || in.Range == "" || strings.HasPrefix(in.ID, "-") || strings.HasPrefix(in.Range, "-") {
				return toolError(fmt.Errorf("id와 range는 비어 있거나 '-'로 시작할 수 없습니다")), nil, nil
			}
			if len(in.Rows) == 0 {
				return toolError(fmt.Errorf("rows에 한 줄 이상이 필요합니다")), nil, nil
			}
			body, err := json.Marshal(in.Rows)
			if err != nil {
				return toolError(err), nil, nil
			}
			args := appendBool([]string{"sheets", command, in.ID, in.Range}, "--parse", in.Parse)
			data, err := climcp.RunWithTempFile(ctx, bin, profileArgs(in.ProfileInput, append(args, "--values-file")), string(body))
			if err != nil {
				return toolError(err), nil, nil
			}
			return textResult(data), nil, nil
		})
}

func registerDocs(s *mcp.Server, bin string) {
	reg(s, bin, "docs_view", "Read a Google Docs document: title and body text", func(in DocsInput) []string {
		return positional([]string{"docs", "view"}, in.ID)
	})
	reg(s, bin, "docs_create", "Create a Google Docs document, optionally with a first text", func(in DocsCreateInput) []string {
		return appendString([]string{"docs", "create", "--title", in.Title}, "--text", in.Text)
	})
	reg(s, bin, "docs_append", "Insert text into a Google Docs document (at the end unless index is set)", func(in DocsAppendInput) []string {
		args := appendString([]string{"docs", "append", "--text", in.Text}, "--tab", in.Tab)
		return positional(appendInt(args, "--index", in.Index), in.ID)
	})
}

func registerSheets(s *mcp.Server, bin string) {
	reg(s, bin, "sheets_view", "Show a spreadsheet's title and sheets", func(in SheetsInput) []string {
		return positional([]string{"sheets", "view"}, in.ID)
	})
	reg(s, bin, "sheets_create", "Create a spreadsheet", func(in SheetsCreateInput) []string {
		return appendEach([]string{"sheets", "create", "--title", in.Title}, "--sheet", in.Sheets)
	})
	reg(s, bin, "sheets_read", "Read the values of a range", func(in SheetsReadInput) []string {
		return positional(appendBool([]string{"sheets", "read"}, "--formulas", in.Formulas), in.ID, in.Range)
	})
	regValues(s, bin, "sheets_write", "Overwrite the values of a range", "write")
	regValues(s, bin, "sheets_append", "Append rows below the table of a range", "append")
}

func registerSlides(s *mcp.Server, bin string) {
	reg(s, bin, "slides_view", "Read a Slides presentation: title and the text of each slide", func(in SlidesInput) []string {
		return positional([]string{"slides", "view"}, in.ID)
	})
	reg(s, bin, "slides_create", "Create a presentation", func(in SlidesCreateInput) []string {
		return []string{"slides", "create", "--title", in.Title}
	})
	reg(s, bin, "slides_replace", "Replace a text on every slide", func(in SlidesReplaceInput) []string {
		args := []string{"slides", "replace", "--find", in.Find, "--replace", in.Replace}
		return positional(appendBool(args, "--match-case", in.MatchCase), in.ID)
	})
}

func registerTasks(s *mcp.Server, bin string) {
	reg(s, bin, "tasks_lists", "List the Google Tasks lists", func(in TaskListsInput) []string {
		return in.PageInput.args([]string{"tasks", "lists"})
	})
	reg(s, bin, "tasks_list", "List the tasks of a list (open ones unless completed)", func(in TasksListInput) []string {
		args := appendString([]string{"tasks", "list"}, "--list", in.List)
		return in.PageInput.args(appendBool(args, "--completed", in.Completed))
	})
	reg(s, bin, "tasks_add", "Add a task", func(in TasksAddInput) []string {
		args := appendString([]string{"tasks", "add", "--title", in.Title}, "--notes", in.Notes)
		return appendString(appendString(args, "--due", in.Due), "--list", in.List)
	})
	reg(s, bin, "tasks_done", "Complete a task", func(in TaskInput) []string {
		return positional(appendString([]string{"tasks", "done"}, "--list", in.List), in.ID)
	})
	reg(s, bin, "tasks_delete", "Delete a task."+blocked, func(in TaskInput) []string {
		return positional(appendString([]string{"tasks", "delete"}, "--list", in.List), in.ID)
	})
}

func registerContacts(s *mcp.Server, bin string) {
	reg(s, bin, "contacts_list", "List my contacts", func(in ContactsListInput) []string {
		return in.PageInput.args([]string{"contacts", "list"})
	})
	reg(s, bin, "contacts_search", "Search contacts by the start of a name, email or phone number", func(in ContactsSearchInput) []string {
		return positional(appendInt([]string{"contacts", "search"}, "--max", in.Max), in.Query)
	})
	reg(s, bin, "contacts_view", "Show one contact", func(in ContactInput) []string {
		return positional([]string{"contacts", "view"}, in.ID)
	})
	reg(s, bin, "contacts_create", "Add a contact", func(in ContactCreateInput) []string {
		return in.ContactFields.args([]string{"contacts", "create"})
	})
	reg(s, bin, "contacts_update", "Change only the given fields of a contact", func(in ContactUpdateInput) []string {
		return positional(in.ContactFields.args([]string{"contacts", "update"}), in.ID)
	})
}

func registerForms(s *mcp.Server, bin string) {
	reg(s, bin, "forms_view", "Show a Google Form: title and questions", func(in FormInput) []string {
		return positional([]string{"forms", "view"}, in.ID)
	})
	reg(s, bin, "forms_responses", "List the responses of a form", func(in FormResponsesInput) []string {
		return positional(in.PageInput.args([]string{"forms", "responses"}), in.ID)
	})
	reg(s, bin, "forms_create", "Create a form (add questions with api_write, api forms)", func(in FormCreateInput) []string {
		args := appendString([]string{"forms", "create", "--title", in.Title}, "--document-title", in.DocumentTitle)
		return appendString(args, "--description", in.Description)
	})
}

func registerMeet(s *mcp.Server, bin string) {
	reg(s, bin, "meet_create", "Create a Google Meet meeting space. access open (anyone with the link joins) is blocked by default.", func(in MeetCreateInput) []string {
		return appendString([]string{"meet", "create"}, "--access", in.Access)
	})
	reg(s, bin, "meet_view", "Show one meeting space", func(in MeetViewInput) []string {
		return positional([]string{"meet", "view"}, in.Space)
	})
	reg(s, bin, "meet_record_list", "List past meeting records, newest first", func(in MeetRecordListInput) []string {
		return in.PageInput.args(appendString([]string{"meet", "record", "list"}, "--filter", in.Filter))
	})
	reg(s, bin, "meet_record_view", "Show one past meeting record", func(in MeetRecordInput) []string {
		return positional([]string{"meet", "record", "view"}, in.Record)
	})
	reg(s, bin, "meet_record_participants", "List who joined a past meeting", func(in MeetParticipantsInput) []string {
		return positional(in.PageInput.args([]string{"meet", "record", "participants"}), in.Record)
	})
}

func registerSearchConsole(s *mcp.Server, bin string) {
	reg(s, bin, "searchconsole_sites", "List the Search Console sites I can see", func(SearchConsoleSitesInput) []string {
		return []string{"searchconsole", "sites"}
	})
	reg(s, bin, "searchconsole_query", "Search performance of a site: clicks, impressions, CTR and position", func(in SearchConsoleQueryInput) []string {
		args := []string{"searchconsole", "query", "--from", in.From, "--to", in.To}
		args = appendString(args, "--dimensions", strings.Join(in.Dimensions, ","))
		args = appendString(args, "--type", in.Type)
		return positional(in.PageInput.args(args), in.Site)
	})
}
