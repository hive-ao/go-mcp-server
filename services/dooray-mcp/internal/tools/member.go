// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// MemberSearchInput is the input for the member_search tool.
type MemberSearchInput struct {
	climcp.ProfileInput
	Name     string `json:"name,omitempty" jsonschema:"member name; partial match works (full name, family name only, or given name only)"`
	Email    string `json:"email,omitempty" jsonschema:"external email address (comma-separated for several)"`
	UserCode string `json:"user_code,omitempty" jsonschema:"member user code"`
}

// MemberMeInput is the input for the member_me tool.
type MemberMeInput struct {
	climcp.ProfileInput
}

func registerMember(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "member_me",
		Annotations: readOnly,
		Description: "Show the caller's own Dooray member info (does not require Admin API). Use it to confirm whose token a profile uses before writing (messages and comments go out under that person's name)",
	}, bin, func(in MemberMeInput) []string {
		return []string{"member", "me"}
	})
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "member_project_list",
		Annotations: readOnly,
		Description: "List project members and their organization member IDs for task assignee/reference selection",
	}, bin, func(in WorkflowListInput) []string {
		return []string{"member", "project-list", "--project", in.Project}
	})
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "member_search",
		Annotations: readOnly,
		Description: "Search Dooray members by name, email or user code (at least one is required) and return " +
			"each match's id (organizationMemberId), name, email and userCode. Use it to find the id needed by " +
			"messenger_dm when only a person's name is known. Name matching is partial, so several people may come back; " +
			"if more than one matches, ask the user which one before sending anything. Works with the regular API token (no Admin API).",
	}, bin, func(in MemberSearchInput) []string {
		args := []string{"member", "search"}
		if in.Name != "" {
			args = append(args, "--name", in.Name)
		}
		if in.Email != "" {
			args = append(args, "--email", in.Email)
		}
		if in.UserCode != "" {
			args = append(args, "--user-code", in.UserCode)
		}
		return args
	})
}
