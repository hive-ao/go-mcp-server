// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// CoverageSummaryInput is the input for the coverage_summary tool.
type CoverageSummaryInput struct {
	Path    string   `json:"path" jsonschema:"absolute path of the repository root (or a subdirectory) whose coverage report to read"`
	Reports []string `json:"reports,omitempty" jsonschema:"coverage report files (JaCoCo XML, Cobertura XML, lcov, Go coverprofile); omit to search the usual locations"`
	Format  string   `json:"format,omitempty" jsonschema:"force the report format instead of auto-detecting"`
	Limit   int      `json:"limit,omitempty" jsonschema:"max files to list (default 50)"`
}

// CoverageUncoveredInput is the input for the coverage_uncovered_changes tool.
type CoverageUncoveredInput struct {
	CoverageSummaryInput
	Base string `json:"base,omitempty" jsonschema:"git ref to diff against (default origin/main); committed and uncommitted changes are both included"`
}

// coverageArgs builds the CLI invocation for sub ("summary" or "uncovered").
func coverageArgs(sub string, in CoverageSummaryInput) []string {
	args := []string{"coverage", sub, "--path", in.Path}
	for _, r := range in.Reports {
		args = append(args, "--report", r)
	}
	args = appendStr(args, "--format", in.Format)
	return appendInt(args, "--limit", in.Limit)
}

func registerCoverage(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "coverage_summary",
		Description: "Read an existing test coverage report and return overall and per-file line coverage (lowest first). " +
			"Reads only: it does not run tests. Generate the report first with the project's own command " +
			"(e.g. go test -coverprofile=cover.out ./..., ./gradlew test jacocoTestReport, vitest --coverage).",
	}, bin, func(in CoverageSummaryInput) []string {
		return coverageArgs("summary", in)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "coverage_uncovered_changes",
		Description: "List the changed lines (vs base, committed + uncommitted + new files) that no test executed, as per-file line ranges " +
			"such as 'Foo.java: 12-15, 40', plus the coverage ratio of the changed executable lines. Source code is not included — open the files locally. " +
			"Workflow: generate the coverage report in the shell -> call this -> write tests that execute those lines -> regenerate the report and call again.",
	}, bin, func(in CoverageUncoveredInput) []string {
		args := coverageArgs("uncovered", in.CoverageSummaryInput)
		return appendStr(args, "--base", in.Base)
	})
}
