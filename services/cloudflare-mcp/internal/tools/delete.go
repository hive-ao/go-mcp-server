// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Delete-shaped tools never invoke cloudflare-cli or the Cloudflare API — they
// are registered so an AI caller can discover the operation and always
// receives a clear "a human must do this directly" message. See CLAUDE.md:
// delete functionality is never provided.

// DNSRecordDeleteInput is the input for the dns_record_delete tool (always refused).
type DNSRecordDeleteInput struct {
	Zone     string `json:"zone" jsonschema:"zone ID or domain name"`
	RecordID string `json:"record_id" jsonschema:"DNS record ID"`
}

func registerDelete(s *mcp.Server) {
	climcp.RegisterRefusedTool[DNSRecordDeleteInput](s, &mcp.Tool{
		Name:        "dns_record_delete",
		Description: "Delete a DNS record. Always refused: deleting DNS records can take a site offline, so a human must do it directly.",
	}, "DNS 레코드 삭제는 AI가 수행하지 않습니다. 삭제하면 서비스가 즉시 끊길 수 있으므로 사람이 Cloudflare 대시보드(해당 도메인 → DNS → Records)에서 직접 삭제하세요.")
}
