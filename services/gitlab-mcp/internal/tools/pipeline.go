// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// PipelineListInput is the input for the pipeline_list tool.
type PipelineListInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Status  string `json:"status,omitempty" jsonschema:"pipeline status filter (running, pending, success, failed, canceled, skipped, etc.)"`
	Ref     string `json:"ref,omitempty" jsonschema:"filter by branch or tag"`
	SHA     string `json:"sha,omitempty" jsonschema:"filter by commit SHA"`
	Source  string `json:"source,omitempty" jsonschema:"filter by trigger source (push, web, schedule, api, etc.)"`
	OrderBy string `json:"order_by,omitempty" jsonschema:"id, status, ref, updated_at, or user_id"`
	Sort    string `json:"sort,omitempty" jsonschema:"asc or desc"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

// PipelineViewInput is the input for the pipeline_view and pipeline_jobs
// tools.
type PipelineViewInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	ID      int    `json:"id" jsonschema:"pipeline ID"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1) — used by pipeline_jobs only"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20) — used by pipeline_jobs only"`
}

// PipelineJobInput is the input for the pipeline_job tool.
type PipelineJobInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	JobID   int    `json:"job_id" jsonschema:"job ID"`
}

func registerPipeline(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_list",
		Description: "List GitLab pipelines for a project",
	}, bin, func(in PipelineListInput) []string {
		args := []string{"pipeline", "list"}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--status", in.Status)
		args = appendStr(args, "--ref", in.Ref)
		args = appendStr(args, "--sha", in.SHA)
		args = appendStr(args, "--source", in.Source)
		args = appendStr(args, "--order-by", in.OrderBy)
		args = appendStr(args, "--sort", in.Sort)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_view",
		Description: "Show a GitLab pipeline's details",
	}, bin, func(in PipelineViewInput) []string {
		args := []string{"pipeline", "view", strconv.Itoa(in.ID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_jobs",
		Description: "List the jobs of a GitLab pipeline",
	}, bin, func(in PipelineViewInput) []string {
		args := []string{"pipeline", "job", "list", strconv.Itoa(in.ID)}
		args = appendStr(args, "--project", in.Project)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_job",
		Description: "Show a GitLab CI job's details",
	}, bin, func(in PipelineJobInput) []string {
		args := []string{"pipeline", "job", "view", strconv.Itoa(in.JobID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_retry",
		Description: "Retry every failed or canceled job of a GitLab pipeline",
	}, bin, func(in PipelineViewInput) []string {
		args := []string{"pipeline", "retry", strconv.Itoa(in.ID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_cancel",
		Description: "Cancel every running job of a GitLab pipeline",
	}, bin, func(in PipelineViewInput) []string {
		args := []string{"pipeline", "cancel", strconv.Itoa(in.ID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_job_retry",
		Description: "Retry a single GitLab CI job",
	}, bin, func(in PipelineJobInput) []string {
		args := []string{"pipeline", "job", "retry", strconv.Itoa(in.JobID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_job_cancel",
		Description: "Cancel a single running GitLab CI job",
	}, bin, func(in PipelineJobInput) []string {
		args := []string{"pipeline", "job", "cancel", strconv.Itoa(in.JobID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_job_play",
		Description: "Trigger a manual GitLab CI job (when: manual) — the job must currently be in the manual (skipped/pending) state",
	}, bin, func(in PipelineJobInput) []string {
		args := []string{"pipeline", "job", "play", strconv.Itoa(in.JobID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "pipeline_job_trace",
		Description: "Fetch the log (trace) of a GitLab CI job — use to diagnose why it failed",
	}, bin, func(in PipelineJobInput) []string {
		args := []string{"pipeline", "job", "trace", strconv.Itoa(in.JobID)}
		return appendStr(args, "--project", in.Project)
	})
}
