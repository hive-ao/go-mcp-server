// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Delete-shaped tools never invoke aws-ro-cli or the AWS API — they are
// registered so an AI caller can discover the operation and always receives a
// clear "a human must do this directly" message. See CLAUDE.md: delete
// functionality is never provided.

// S3ObjectDeleteInput is the input for the s3_object_delete tool (always refused).
type S3ObjectDeleteInput struct {
	Bucket string `json:"bucket" jsonschema:"S3 bucket name"`
	Key    string `json:"key" jsonschema:"object key"`
}

func registerDelete(s *mcp.Server) {
	climcp.RegisterRefusedTool[S3ObjectDeleteInput](s, &mcp.Tool{
		Name:        "s3_object_delete",
		Description: "Delete an S3 object. Always refused: deletion is irreversible, so a human must do it directly.",
	}, "S3 객체 삭제는 AI가 수행하지 않습니다. 되돌릴 수 없으므로 사람이 AWS 콘솔(S3 → 버킷 → 객체)이나 본인 AWS CLI로 직접 삭제하세요.")
}
