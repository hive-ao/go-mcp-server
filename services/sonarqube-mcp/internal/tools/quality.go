// @author Seok Kyun. Choi.
// @since 2026-10-10
package tools

import (
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// defaultSeverities is "HIGH or above" across both severity vocabularies
	// (10.x impacts and the legacy severities), to keep issue_list small.
	defaultSeverities = "HIGH,BLOCKER,CRITICAL"
	// allSeverities lets the caller turn the default severity filter off.
	allSeverities = "ALL"
)

// QualityGateInput is the input for the quality_gate_status tool.
type QualityGateInput struct {
	Profile     string `json:"profile,omitempty" jsonschema:"sonar-cli profile name; omit for the default profile"`
	Project     string `json:"project" jsonschema:"SonarQube project key"`
	Branch      string `json:"branch,omitempty" jsonschema:"branch name; omit for the default branch (not together with pull_request)"`
	PullRequest string `json:"pull_request,omitempty" jsonschema:"pull request number (not together with branch)"`
}

// IssueListInput is the input for the issue_list tool.
type IssueListInput struct {
	Profile     string `json:"profile,omitempty" jsonschema:"sonar-cli profile name; omit for the default profile"`
	Project     string `json:"project" jsonschema:"SonarQube project key"`
	Branch      string `json:"branch,omitempty" jsonschema:"branch name; omit for the default branch (not together with pull_request)"`
	PullRequest string `json:"pull_request,omitempty" jsonschema:"pull request number (not together with branch)"`
	NewCode     *bool  `json:"new_code,omitempty" jsonschema:"only issues in the new code period (default true: the quality gate judges new code)"`
	Severity    string `json:"severity,omitempty" jsonschema:"comma-separated severities: HIGH, MEDIUM, LOW, BLOCKER, CRITICAL, MAJOR, MINOR, INFO; default HIGH,BLOCKER,CRITICAL; ALL for no filter"`
	Type        string `json:"type,omitempty" jsonschema:"comma-separated BUG, VULNERABILITY, CODE_SMELL; omit for all"`
	File        string `json:"file,omitempty" jsonschema:"limit to one file path"`
	Limit       int    `json:"limit,omitempty" jsonschema:"max issues (default 50, max 500); the response says whether it was truncated"`
}

// MeasuresInput is the input for the measures tool.
type MeasuresInput struct {
	Profile     string   `json:"profile,omitempty" jsonschema:"sonar-cli profile name; omit for the default profile"`
	Project     string   `json:"project" jsonschema:"SonarQube project key"`
	Branch      string   `json:"branch,omitempty" jsonschema:"branch name; omit for the default branch (not together with pull_request)"`
	PullRequest string   `json:"pull_request,omitempty" jsonschema:"pull request number (not together with branch)"`
	Metrics     []string `json:"metrics,omitempty" jsonschema:"metric keys; default coverage, new_coverage, new_lines_to_cover, new_uncovered_lines, bugs, vulnerabilities, code_smells, duplicated_lines_density"`
}

// RuleViewInput is the input for the rule_view tool.
type RuleViewInput struct {
	Profile string `json:"profile,omitempty" jsonschema:"sonar-cli profile name; omit for the default profile"`
	Rule    string `json:"rule" jsonschema:"rule key as shown on an issue, e.g. java:S1481"`
}

func scopeArgs(args []string, profile, branch, pullRequest string) []string {
	args = appendStr(args, "--profile", profile)
	args = appendStr(args, "--branch", branch)
	return appendStr(args, "--pull-request", pullRequest)
}

func registerQuality(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "quality_gate_status",
		Description: "Show whether a project's quality gate passed and, if not, the failed conditions (metric, threshold, actual value). " +
			"Start here when a build or pull request fails the gate; then use issue_list and coverage_files.",
	}, bin, func(in QualityGateInput) []string {
		args := []string{"qualitygate", "status", in.Project}
		return scopeArgs(args, in.Profile, in.Branch, in.PullRequest)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "issue_list",
		Description: "List unresolved SonarQube issues (bugs, vulnerabilities, code smells) with rule, file, line and message. " +
			"Defaults to new-code issues of HIGH severity or above, 50 at most, to keep the answer small; widen with new_code=false, severity=ALL, limit. " +
			"Use rule_view with an issue's rule key to learn how to fix it.",
	}, bin, func(in IssueListInput) []string {
		args := []string{"issue", "list", in.Project}
		args = scopeArgs(args, in.Profile, in.Branch, in.PullRequest)
		if in.NewCode == nil || *in.NewCode {
			args = append(args, "--new-code")
		}
		switch {
		case in.Severity == "":
			args = append(args, "--severity", defaultSeverities)
		case !strings.EqualFold(in.Severity, allSeverities):
			args = append(args, "--severity", in.Severity)
		}
		args = appendStr(args, "--type", in.Type)
		args = appendStr(args, "--file", in.File)
		return appendInt(args, "--limit", in.Limit)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "measures",
		Description: "Read project metrics: coverage, new-code coverage, new uncovered lines, bugs, vulnerabilities, code smells, duplication. Pass metrics to ask for other metric keys.",
	}, bin, func(in MeasuresInput) []string {
		args := []string{"measure", "get", in.Project}
		args = scopeArgs(args, in.Profile, in.Branch, in.PullRequest)
		if len(in.Metrics) > 0 {
			args = append(args, "--metrics", strings.Join(in.Metrics, ","))
		}
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "rule_view",
		Description: "Show a SonarQube rule: name, severity, description as plain text and how to fix it. Use the rule key from an issue.",
	}, bin, func(in RuleViewInput) []string {
		args := []string{"rule", "view", in.Rule}
		return appendStr(args, "--profile", in.Profile)
	})
}
