// @author Seok Kyun. Choi.
// @since 2026-07-26
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// EventsInput is the input for the mr_events/issue_events tools.
type EventsInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IID     int    `json:"iid" jsonschema:"merge request or issue IID"`
	Type    string `json:"type,omitempty" jsonschema:"history type: label, state, or milestone (default: label)"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

// registerEvents mounts the read-only label/state/milestone change history
// tool for entity (mr or issue).
func registerEvents(s *mcp.Server, bin, entity string) {
	entityLabel := "merge request"
	if entity == "issue" {
		entityLabel = "issue"
	}

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        entity + "_events",
		Description: "List the label/state/milestone change history of a " + entityLabel + " (read-only, for audit purposes)",
	}, bin, func(in EventsInput) []string {
		args := []string{entity, "events", strconv.Itoa(in.IID)}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--type", in.Type)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})
}
