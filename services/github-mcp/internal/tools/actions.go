// @author Seok Kyun. Choi.
// @since 2026-10-24
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ActionsPermissionViewInput is the input for the actions_permission_view tool.
type ActionsPermissionViewInput struct {
	climcp.ProfileInput
	Repo string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
}

// ActionsPermissionUpdateInput is the input for the actions_permission_update tool.
// Only the fields that are set are changed; the allow-list fields apply only
// when allowed_actions is "selected".
type ActionsPermissionUpdateInput struct {
	climcp.ProfileInput
	Repo                         string   `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Enabled                      *bool    `json:"enabled,omitempty" jsonschema:"whether Actions is enabled for the repository"`
	AllowedActions               string   `json:"allowed_actions,omitempty" jsonschema:"allowed action scope: all, local_only or selected"`
	GithubOwnedAllowed           *bool    `json:"github_owned_allowed,omitempty" jsonschema:"allow GitHub-owned actions (only when allowed_actions is selected)"`
	VerifiedAllowed              *bool    `json:"verified_allowed,omitempty" jsonschema:"allow actions by verified creators (only when allowed_actions is selected)"`
	PatternsAllowed              []string `json:"patterns_allowed,omitempty" jsonschema:"allowed action patterns, replaces the existing list (only when allowed_actions is selected)"`
	DefaultWorkflowPermissions   string   `json:"default_workflow_permissions,omitempty" jsonschema:"default GITHUB_TOKEN permission: read or write"`
	CanApprovePullRequestReviews *bool    `json:"can_approve_pull_request_reviews,omitempty" jsonschema:"allow workflows to approve pull request reviews"`
}

func registerActions(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "actions_permission_view",
		Description: "Show a repository's GitHub Actions permissions (enabled, allowed actions, default GITHUB_TOKEN permission)",
	}, bin, func(in ActionsPermissionViewInput) []string {
		args := []string{"actions", "permission", "view"}
		return appendStr(args, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "actions_permission_update",
		Description: "Update a repository's GitHub Actions permissions; only the fields you set are changed",
	}, bin, func(in ActionsPermissionUpdateInput) []string {
		args := []string{"actions", "permission", "update"}
		args = appendStr(args, "--repo", in.Repo)
		args = appendOptBool(args, "--enabled", in.Enabled)
		args = appendStr(args, "--allowed-actions", in.AllowedActions)
		args = appendOptBool(args, "--github-owned-allowed", in.GithubOwnedAllowed)
		args = appendOptBool(args, "--verified-allowed", in.VerifiedAllowed)
		args = appendStrSlice(args, "--patterns-allowed", in.PatternsAllowed)
		args = appendStr(args, "--default-workflow-permissions", in.DefaultWorkflowPermissions)
		args = appendOptBool(args, "--can-approve-pull-request-reviews", in.CanApprovePullRequestReviews)
		return args
	})
}
