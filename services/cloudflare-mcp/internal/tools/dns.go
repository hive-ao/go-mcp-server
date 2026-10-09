// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DNSRecordListInput is the input for the dns_record_list tool.
type DNSRecordListInput struct {
	Zone    string `json:"zone" jsonschema:"zone ID or domain name"`
	Type    string `json:"type,omitempty" jsonschema:"record type filter (A, AAAA, CNAME, TXT, MX, ...)"`
	Name    string `json:"name,omitempty" jsonschema:"record name filter: www, @, or a full name"`
	Limit   int    `json:"limit,omitempty" jsonschema:"max records to return (default 50, max 500)"`
	Profile string `json:"profile,omitempty" jsonschema:"cloudflare-cli profile (account) to use; omit for the default profile"`
}

// DNSRecordCreateInput is the input for the dns_record_create tool.
type DNSRecordCreateInput struct {
	Zone    string `json:"zone" jsonschema:"zone ID or domain name"`
	Type    string `json:"type" jsonschema:"record type (A, AAAA, CNAME, TXT, MX, ...)"`
	Name    string `json:"name" jsonschema:"record name: www, @, or a full name"`
	Content string `json:"content" jsonschema:"record value (IP address, target hostname, text, ...)"`
	TTL     int    `json:"ttl,omitempty" jsonschema:"TTL in seconds; omit or 0 for automatic"`
	Proxied bool   `json:"proxied,omitempty" jsonschema:"route through Cloudflare's proxy (A, AAAA, CNAME only)"`
	Comment string `json:"comment,omitempty" jsonschema:"free-text note stored on the record"`
	Profile string `json:"profile,omitempty" jsonschema:"cloudflare-cli profile (account) to use; omit for the default profile"`
}

func registerDNS(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "dns_record_list",
		Description: "List a zone's DNS records (ID, type, name, content, proxied, TTL)",
	}, bin, func(in DNSRecordListInput) []string {
		args := []string{"dns", "list", in.Zone}
		args = appendStr(args, "--type", in.Type)
		args = appendStr(args, "--name", in.Name)
		args = appendInt(args, "--limit", in.Limit)
		return appendStr(args, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "dns_record_create",
		Description: "Add a DNS record. Add-only: if a record with the same type and name already exists nothing is created " +
			"and a conflict error is returned. Existing records are never modified or removed. Confirm the values with the user first.",
	}, bin, func(in DNSRecordCreateInput) []string {
		args := []string{"dns", "create", in.Zone, "--type", in.Type, "--name", in.Name, "--content", in.Content}
		args = appendInt(args, "--ttl", in.TTL)
		if in.Proxied {
			args = append(args, "--proxied")
		}
		args = appendStr(args, "--comment", in.Comment)
		return appendStr(args, "--profile", in.Profile)
	})
}
