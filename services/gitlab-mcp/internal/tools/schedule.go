// @author Seok Kyun. Choi.
// @since 2026-10-24
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// ScheduleListInput is the input for the pipeline_schedule_list tool.
type ScheduleListInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
}

// ScheduleIDInput is the input for the pipeline_schedule_view and
// pipeline_schedule_run tools.
type ScheduleIDInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	ID      int    `json:"id" jsonschema:"pipeline schedule ID"`
}

// ScheduleCreateInput is the input for the pipeline_schedule_create tool.
type ScheduleCreateInput struct {
	climcp.ProfileInput
	Project      string   `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Description  string   `json:"description" jsonschema:"schedule description"`
	Ref          string   `json:"ref" jsonschema:"branch or tag the schedule runs on"`
	Cron         string   `json:"cron" jsonschema:"cron expression, e.g. '0 3 * * *'"`
	CronTimezone string   `json:"cron_timezone,omitempty" jsonschema:"cron timezone, e.g. Asia/Seoul"`
	Active       *bool    `json:"active,omitempty" jsonschema:"whether the schedule is active (default: true)"`
	Inputs       []string `json:"inputs,omitempty" jsonschema:"spec:inputs values as KEY=VALUE entries"`
	Variables    []string `json:"variables,omitempty" jsonschema:"schedule CI variables as KEY=VALUE entries"`
}

// ScheduleUpdateInput is the input for the pipeline_schedule_update tool.
// Only the fields that are provided change.
type ScheduleUpdateInput struct {
	climcp.ProfileInput
	Project      string   `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	ID           int      `json:"id" jsonschema:"pipeline schedule ID"`
	Description  string   `json:"description,omitempty" jsonschema:"new schedule description"`
	Ref          string   `json:"ref,omitempty" jsonschema:"new branch or tag"`
	Cron         string   `json:"cron,omitempty" jsonschema:"new cron expression"`
	CronTimezone string   `json:"cron_timezone,omitempty" jsonschema:"new cron timezone"`
	Active       *bool    `json:"active,omitempty" jsonschema:"activate (true) or deactivate (false) the schedule"`
	Inputs       []string `json:"inputs,omitempty" jsonschema:"inputs as KEY=VALUE entries — only the named inputs are added or changed"`
	Variables    []string `json:"variables,omitempty" jsonschema:"CI variables as KEY=VALUE entries — updated if present, created otherwise"`
	UnsetVars    []string `json:"unset_variables,omitempty" jsonschema:"schedule CI variable keys to remove (only keys the schedule has); re-add with variables"`
}

func registerSchedule(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_schedule_list",
		Description: "List the pipeline schedules of a GitLab project",
	}, bin, func(in ScheduleListInput) []string {
		return appendStr([]string{"pipeline", "schedule", "list"}, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_schedule_view",
		Description: "Show a GitLab pipeline schedule's details, including its inputs and variables",
	}, bin, func(in ScheduleIDInput) []string {
		args := []string{"pipeline", "schedule", "view", strconv.Itoa(in.ID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_schedule_create",
		Description: "Create a GitLab pipeline schedule (cron, ref, optional inputs and variables)",
	}, bin, func(in ScheduleCreateInput) []string {
		args := []string{"pipeline", "schedule", "create"}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--description", in.Description)
		args = appendStr(args, "--ref", in.Ref)
		args = appendStr(args, "--cron", in.Cron)
		args = appendStr(args, "--cron-timezone", in.CronTimezone)
		args = appendOptBool(args, "--active", in.Active)
		args = appendStrSlice(args, "--input", in.Inputs)
		return appendStrSlice(args, "--var", in.Variables)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_schedule_update",
		Description: "Update a GitLab pipeline schedule — only the provided fields change (cron, ref, active, inputs, variables, unset_variables)",
	}, bin, func(in ScheduleUpdateInput) []string {
		args := []string{"pipeline", "schedule", "update", strconv.Itoa(in.ID)}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--description", in.Description)
		args = appendStr(args, "--ref", in.Ref)
		args = appendStr(args, "--cron", in.Cron)
		args = appendStr(args, "--cron-timezone", in.CronTimezone)
		args = appendOptBool(args, "--active", in.Active)
		args = appendStrSlice(args, "--input", in.Inputs)
		args = appendStrSlice(args, "--var", in.Variables)
		return appendStrSlice(args, "--unset-var", in.UnsetVars)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_schedule_run",
		Description: "Run a GitLab pipeline schedule now — the pipeline may run deploy jobs",
	}, bin, func(in ScheduleIDInput) []string {
		args := []string{"pipeline", "schedule", "run", strconv.Itoa(in.ID), "--yes"}
		return appendStr(args, "--project", in.Project)
	})
}
