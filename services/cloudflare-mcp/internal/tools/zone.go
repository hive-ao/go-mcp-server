// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ZoneListInput is the input for the zone_list tool.
type ZoneListInput struct {
	Name    string `json:"name,omitempty" jsonschema:"filter by exact domain name (e.g. example.com)"`
	Limit   int    `json:"limit,omitempty" jsonschema:"max zones to return (default 50, max 500)"`
	Profile string `json:"profile,omitempty" jsonschema:"cloudflare-cli profile (account) to use; omit for the default profile"`
}

// ZoneViewInput is the input for the zone_view tool.
type ZoneViewInput struct {
	Zone    string `json:"zone" jsonschema:"zone ID or domain name"`
	Profile string `json:"profile,omitempty" jsonschema:"cloudflare-cli profile (account) to use; omit for the default profile"`
}

func registerZone(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "zone_list",
		Description: "List Cloudflare zones (domains) the token can access: ID, name, status. Use this to find a zone before listing its DNS records.",
	}, bin, func(in ZoneListInput) []string {
		args := []string{"zone", "list"}
		args = appendStr(args, "--name", in.Name)
		args = appendInt(args, "--limit", in.Limit)
		return appendStr(args, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "zone_view",
		Description: "Show a zone's status, nameservers, and plan",
	}, bin, func(in ZoneViewInput) []string {
		return appendStr([]string{"zone", "view", in.Zone}, "--profile", in.Profile)
	})
}
