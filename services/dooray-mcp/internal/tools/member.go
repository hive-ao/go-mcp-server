// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/syakuis/pkg/climcp"
)

func registerMember(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "member_me",
		Description: "Show the caller's own Dooray member info (does not require Admin API)",
	}, bin, func(in struct{}) []string {
		return []string{"member", "me"}
	})
}
