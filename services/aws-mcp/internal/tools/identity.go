// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Scope selects the AWS credentials and region every tool runs with.
type Scope struct {
	Profile string `json:"profile,omitempty" jsonschema:"AWS shared-config profile name; omit for the default credential chain"`
	Region  string `json:"region,omitempty" jsonschema:"AWS region (e.g. ap-northeast-2); omit for the profile's default region"`
}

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
}
