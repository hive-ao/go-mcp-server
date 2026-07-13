// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/syakuis/pkg/climcp"
)

// RunListInput is the input for the run_list tool.
type RunListInput struct {
	Repo    string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Status  string `json:"status,omitempty" jsonschema:"filter by status (queued, in_progress, completed, etc.)"`
	Branch  string `json:"branch,omitempty" jsonschema:"filter by branch"`
	Event   string `json:"event,omitempty" jsonschema:"filter by trigger event (push, pull_request, schedule, etc.)"`
	Actor   string `json:"actor,omitempty" jsonschema:"filter by the user who triggered the run"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

// RunViewInput is the input for the run_view tool.
type RunViewInput struct {
	Repo string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	ID   int64  `json:"id" jsonschema:"workflow run ID"`
}

// RunJobsInput is the input for the run_jobs tool.
type RunJobsInput struct {
	Repo    string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	ID      int64  `json:"id" jsonschema:"workflow run ID"`
	Page    int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

// RunJobInput is the input for the run_job tool.
type RunJobInput struct {
	Repo  string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	JobID int64  `json:"job_id" jsonschema:"job ID"`
}

func registerRun(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "run_list",
		Description: "List a repository's GitHub Actions workflow run history",
	}, bin, func(in RunListInput) []string {
		args := []string{"run", "list"}
		args = appendStr(args, "--repo", in.Repo)
		args = appendStr(args, "--status", in.Status)
		args = appendStr(args, "--branch", in.Branch)
		args = appendStr(args, "--event", in.Event)
		args = appendStr(args, "--actor", in.Actor)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "run_view",
		Description: "Show a GitHub Actions workflow run's details",
	}, bin, func(in RunViewInput) []string {
		args := []string{"run", "view", strconv.FormatInt(in.ID, 10)}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "run_jobs",
		Description: "List the jobs within a GitHub Actions workflow run",
	}, bin, func(in RunJobsInput) []string {
		args := []string{"run", "jobs", strconv.FormatInt(in.ID, 10)}
		args = appendStr(args, "--repo", in.Repo)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "run_job",
		Description: "Show a GitHub Actions job's details (use to see which step failed)",
	}, bin, func(in RunJobInput) []string {
		args := []string{"run", "job", strconv.FormatInt(in.JobID, 10)}
		return appendStr(args, "--repo", in.Repo)
	})
}
