// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every whitelisted aws-mcp tool on server, each
// invoking the aws-ro-cli binary at bin. aws-ro-cli is read-only, so the only
// write-shaped tool is the refused s3_object_delete stub.
func RegisterAll(s *mcp.Server, bin string) {
	registerIdentity(s, bin)
	registerCompute(s, bin)
	registerStorage(s, bin)
	registerDelete(s)
}
