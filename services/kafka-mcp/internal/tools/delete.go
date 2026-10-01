// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// Delete-shaped tools never invoke kafka-cli or the Kafka wire protocol —
// they are registered so an AI caller can discover the operation and
// always receives a clear "a human must do this directly" message, instead
// of the tool not existing at all. See CLAUDE.md: delete functionality is
// never provided. Unlike gitlab-mcp/dooray-mcp, this is the only such stub
// here — go-integrations-sdk/pkg/kafka has no other write functions to stub
// (no produce, no config change, no offset commit), so there is nothing
// else to register a refusal for.

// TopicDeleteInput is the input for the topic_delete tool (always refused).
type TopicDeleteInput struct {
	Name string `json:"name" jsonschema:"topic name"`
}

func registerDelete(s *mcp.Server) {
	climcp.RegisterRefusedTool[TopicDeleteInput](s, &mcp.Tool{
		Name:        "topic_delete",
		Description: "Delete a Kafka topic (always refused — irreversible, requires a human)",
	}, "topic delete는 지원하지 않습니다: 토픽 삭제는 그 안의 모든 메시지가 되돌릴 수 없이 사라지는 작업입니다. Kafka 운영 도구(Kafbat UI 등)에서 사람이 직접 삭제해야 합니다")
}
