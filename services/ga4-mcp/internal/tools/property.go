// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// AccountSummariesInput is the input for the account_summaries tool.
type AccountSummariesInput struct {
	climcp.ProfileInput
}

// PropertyViewInput is the input for the property_view tool.
type PropertyViewInput struct {
	climcp.ProfileInput
	Property string `json:"property,omitempty" jsonschema:"GA4 property ID (123456789 or properties/123456789); omit for the CLI's default property"`
}

// MetadataInput is the input for the metadata tool.
type MetadataInput struct {
	climcp.ProfileInput
	Property string `json:"property,omitempty" jsonschema:"GA4 property ID; omit for the default property"`
	Query    string `json:"query,omitempty" jsonschema:"substring to match against dimension/metric names and descriptions"`
	Kind     string `json:"kind,omitempty" jsonschema:"dimension or metric (omit for both)"`
}

func registerProperty(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "account_summaries",
		Description: "List the GA4 accounts and properties (IDs and display names) the credentials can access. Use this to find a property ID.",
	}, bin, func(in AccountSummariesInput) []string {
		return []string{"account", "summaries"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "property_view",
		Description: "Show a GA4 property's time zone, currency, and creation time",
	}, bin, func(in PropertyViewInput) []string {
		args := []string{"property", "view"}
		if in.Property != "" {
			args = append(args, in.Property)
		}
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "metadata",
		Description: "List the dimensions and metrics usable in reports. The full list is hundreds of entries: " +
			"pass Query and/or Kind to narrow it. Without any filter only API names are returned.",
	}, bin, func(in MetadataInput) []string {
		args := []string{"metadata"}
		args = appendStr(args, "--property", in.Property)
		args = appendStr(args, "--query", in.Query)
		args = appendStr(args, "--kind", in.Kind)
		return args
	})
}
