// @author Seok Kyun. Choi.
// @since 2026-07-26
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// TimeGetInput is the input for the mr_time_get/issue_time_get tools.
type TimeGetInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IID     int    `json:"iid" jsonschema:"merge request or issue IID"`
}

// TimeEstimateInput is the input for the mr_time_estimate/issue_time_estimate
// tools.
type TimeEstimateInput struct {
	climcp.ProfileInput
	Project  string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IID      int    `json:"iid" jsonschema:"merge request or issue IID"`
	Duration string `json:"duration" jsonschema:"human duration, e.g. 3h30m"`
}

// TimeSpendInput is the input for the mr_time_spend/issue_time_spend tools.
type TimeSpendInput struct {
	climcp.ProfileInput
	Project  string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IID      int    `json:"iid" jsonschema:"merge request or issue IID"`
	Duration string `json:"duration" jsonschema:"human duration, e.g. 1h30m"`
	Summary  string `json:"summary,omitempty" jsonschema:"note to attach to the logged time"`
}

// registerTimeTrack mounts the time-tracking tools for entity (mr or
// issue) — GitLab's time-tracking API is identical for both, but gitlab-cli
// exposes them as separate subcommand trees.
func registerTimeTrack(s *mcp.Server, bin, entity string) {
	prefix := entity + "_time"
	entityLabel := "merge request"
	if entity == "issue" {
		entityLabel = "issue"
	}

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        prefix + "_get",
		Description: "Get the current time estimate and total time spent on a " + entityLabel,
	}, bin, func(in TimeGetInput) []string {
		args := []string{entity, "time", "get", strconv.Itoa(in.IID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        prefix + "_estimate",
		Description: "Set the time estimate on a " + entityLabel,
	}, bin, func(in TimeEstimateInput) []string {
		args := []string{entity, "time", "estimate", strconv.Itoa(in.IID), in.Duration}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        prefix + "_reset_estimate",
		Description: "Clear the time estimate on a " + entityLabel + " (reversible via " + prefix + "_estimate)",
	}, bin, func(in TimeGetInput) []string {
		args := []string{entity, "time", "reset-estimate", strconv.Itoa(in.IID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        prefix + "_spend",
		Description: "Log spent time on a " + entityLabel,
	}, bin, func(in TimeSpendInput) []string {
		args := []string{entity, "time", "spend", strconv.Itoa(in.IID), in.Duration}
		args = appendStr(args, "--project", in.Project)
		return appendStr(args, "--summary", in.Summary)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        prefix + "_reset_spend",
		Description: "Clear the logged spent time on a " + entityLabel,
	}, bin, func(in TimeGetInput) []string {
		args := []string{entity, "time", "reset-spend", strconv.Itoa(in.IID)}
		return appendStr(args, "--project", in.Project)
	})
}
