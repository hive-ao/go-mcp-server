// @author Seok Kyun. Choi.
// @since 2026-10-10
package tools

import (
	"strconv"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// CoverageFilesInput is the input for the coverage_files tool.
type CoverageFilesInput struct {
	Profile     string `json:"profile,omitempty" jsonschema:"sonar-cli profile name; omit for the default profile"`
	Project     string `json:"project" jsonschema:"SonarQube project key"`
	Branch      string `json:"branch,omitempty" jsonschema:"branch name; omit for the default branch (not together with pull_request)"`
	PullRequest string `json:"pull_request,omitempty" jsonschema:"pull request number (not together with branch)"`
	NewCode     *bool  `json:"new_code,omitempty" jsonschema:"rank by uncovered lines in the new code period (default true)"`
	Limit       int    `json:"limit,omitempty" jsonschema:"max files (default 20, max 500)"`
}

// UncoveredLinesInput is the input for the uncovered_lines tool.
type UncoveredLinesInput struct {
	Profile     string `json:"profile,omitempty" jsonschema:"sonar-cli profile name; omit for the default profile"`
	FileKey     string `json:"file_key" jsonschema:"SonarQube file key as returned by coverage_files, e.g. my-project:src/main/Foo.java"`
	Branch      string `json:"branch,omitempty" jsonschema:"branch name; omit for the default branch (not together with pull_request)"`
	PullRequest string `json:"pull_request,omitempty" jsonschema:"pull request number (not together with branch)"`
	From        int    `json:"from,omitempty" jsonschema:"first line, 1-based; omit for the start of the file"`
	To          int    `json:"to,omitempty" jsonschema:"last line; omit for the end of the file"`
}

func registerCoverage(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "coverage_files",
		Description: "List the files with the most uncovered lines (new code by default), 20 at most. " +
			"Then call uncovered_lines on a file to see which lines, and write the missing tests locally.",
	}, bin, func(in CoverageFilesInput) []string {
		args := []string{"coverage", "files", in.Project}
		args = scopeArgs(args, in.Profile, in.Branch, in.PullRequest)
		if in.NewCode == nil || *in.NewCode {
			args = append(args, "--new-code")
		}
		return appendInt(args, "--limit", in.Limit)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "uncovered_lines",
		Description: "List the uncovered line numbers of one file and whether each is in the new code. " +
			"Returns line numbers only, no source text: read the file locally.",
	}, bin, func(in UncoveredLinesInput) []string {
		args := []string{"coverage", "lines", in.FileKey}
		args = scopeArgs(args, in.Profile, in.Branch, in.PullRequest)
		if in.From > 0 {
			args = append(args, "--from", strconv.Itoa(in.From))
		}
		if in.To > 0 {
			args = append(args, "--to", strconv.Itoa(in.To))
		}
		return args
	})
}
