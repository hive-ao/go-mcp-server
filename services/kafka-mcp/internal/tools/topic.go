// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// TopicListInput is the input for the topic_list tool.
type TopicListInput struct {
	climcp.ProfileInput
}

// TopicViewInput is the input for the topic_view tool.
type TopicViewInput struct {
	climcp.ProfileInput
	Name string `json:"name" jsonschema:"topic name"`
}

// TopicConfigInput is the input for the topic_config tool.
type TopicConfigInput struct {
	climcp.ProfileInput
	Name string `json:"name" jsonschema:"topic name"`
}

// TopicOffsetsInput is the input for the topic_offsets tool.
type TopicOffsetsInput struct {
	climcp.ProfileInput
	Name string `json:"name" jsonschema:"topic name"`
}

func registerTopic(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "topic_list",
		Description: "List every Kafka topic, with partition count and replication factor",
	}, bin, func(in TopicListInput) []string {
		return []string{"topic", "list"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "topic_view",
		Description: "Show a Kafka topic's per-partition leader, replicas, and in-sync replicas",
	}, bin, func(in TopicViewInput) []string {
		return []string{"topic", "view", in.Name}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "topic_config",
		Description: "Show a Kafka topic's effective configuration",
	}, bin, func(in TopicConfigInput) []string {
		return []string{"topic", "config", in.Name}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "topic_offsets",
		Description: "Show a Kafka topic's per-partition start (log-start) and end (high-watermark) offsets",
	}, bin, func(in TopicOffsetsInput) []string {
		return []string{"topic", "offsets", in.Name}
	})
}
