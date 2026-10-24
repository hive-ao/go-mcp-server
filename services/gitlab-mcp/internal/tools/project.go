// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// ProjectListInput is the input for the project_list tool.
type ProjectListInput struct {
	climcp.ProfileInput
	Group            string `json:"group,omitempty" jsonschema:"group path to list projects from; omit to use the server's default group"`
	IncludeSubgroups *bool  `json:"include_subgroups,omitempty" jsonschema:"include projects from subgroups (default: true)"`
	Search           string `json:"search,omitempty" jsonschema:"filter by project name"`
	Page             int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage          int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

// ProjectViewInput is the input for the project_view tool.
type ProjectViewInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"GitLab project path (group/project)"`
}

// ProjectCIUpdateInput is the input for the project_ci_update tool. Only the
// fields that are provided change.
type ProjectCIUpdateInput struct {
	climcp.ProfileInput
	Project                              string `json:"project" jsonschema:"GitLab project path (group/project)"`
	BuildTimeout                         int    `json:"build_timeout,omitempty" jsonschema:"job timeout in seconds"`
	CIConfigPath                         string `json:"ci_config_path,omitempty" jsonschema:"CI config file path, e.g. .gitlab-ci.yml"`
	DefaultGitDepth                      *int   `json:"default_git_depth,omitempty" jsonschema:"default git clone depth (0 = full clone)"`
	PipelineVariablesMinimumOverrideRole string `json:"pipeline_variables_minimum_override_role,omitempty" jsonschema:"minimum role allowed to set pipeline variables: no_one_allowed, developer, maintainer, or owner"`
	RestrictUserDefinedVariables         *bool  `json:"restrict_user_defined_variables,omitempty" jsonschema:"restrict user-defined variables (legacy setting)"`
}

func registerProject(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_list",
		Description: "List GitLab projects in a group",
	}, bin, func(in ProjectListInput) []string {
		args := []string{"project", "list"}
		if in.Group != "" {
			args = append(args, in.Group)
		}
		args = appendOptBool(args, "--include-subgroups", in.IncludeSubgroups)
		args = appendStr(args, "--search", in.Search)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_view",
		Description: "Show a GitLab project's details",
	}, bin, func(in ProjectViewInput) []string {
		return []string{"project", "view", in.Project}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_archive",
		Description: "Archive a GitLab project (makes it read-only; reversible with project_unarchive)",
	}, bin, func(in ProjectViewInput) []string {
		return []string{"project", "archive", in.Project}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_unarchive",
		Description: "Unarchive a GitLab project (restores write access)",
	}, bin, func(in ProjectViewInput) []string {
		return []string{"project", "unarchive", in.Project}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_ci_view",
		Description: "Show a GitLab project's CI/CD settings (job timeout, CI config path, pipeline variables minimum override role, etc.)",
	}, bin, func(in ProjectViewInput) []string {
		return []string{"project", "ci", "view", in.Project}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "project_ci_update",
		Description: "Update a GitLab project's CI/CD settings — only the provided fields change",
	}, bin, func(in ProjectCIUpdateInput) []string {
		args := []string{"project", "ci", "update", in.Project}
		args = appendInt(args, "--build-timeout", in.BuildTimeout)
		args = appendStr(args, "--ci-config-path", in.CIConfigPath)
		if in.DefaultGitDepth != nil {
			args = append(args, "--default-git-depth="+strconv.Itoa(*in.DefaultGitDepth))
		}
		args = appendStr(args, "--pipeline-variables-minimum-override-role", in.PipelineVariablesMinimumOverrideRole)
		return appendOptBool(args, "--restrict-user-defined-variables", in.RestrictUserDefinedVariables)
	})
}
