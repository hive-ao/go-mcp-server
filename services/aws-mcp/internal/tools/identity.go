// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Scope selects the AWS credentials and region every tool runs with.
type Scope struct {
	Profile string `json:"profile,omitempty" jsonschema:"aws-ro-cli profile name; omit for default"`
	Region  string `json:"region,omitempty" jsonschema:"AWS region (e.g. ap-northeast-2); omit for the profile's region"`
}

// ProfileListInput is the input for the profile_list tool.
type ProfileListInput struct{}

// scopeArgs appends the --profile/--region flags of s to args.
func scopeArgs(args []string, s Scope) []string {
	args = appendStr(args, "--profile", s.Profile)
	return appendStr(args, "--region", s.Region)
}

func registerIdentity(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "caller_identity",
		Description: "Show which AWS account, ARN, and role the credentials resolve to (STS GetCallerIdentity). Call this first to confirm the profile points at the intended account.",
	}, bin, func(in Scope) []string {
		return scopeArgs([]string{"whoami"}, in)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "profile_list",
		Description: "List the aws-ro-cli profiles (name, region, which is the default). Keys are never returned. Every other tool takes an optional `profile` input; omit it for default.",
	}, bin, func(in ProfileListInput) []string {
		return []string{"config", "profile", "list"}
	})
}
