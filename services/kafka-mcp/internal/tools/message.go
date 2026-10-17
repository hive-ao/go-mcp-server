// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// MessagePeekInput is the input for the message_peek tool.
type MessagePeekInput struct {
	climcp.ProfileInput
	Topic     string `json:"topic" jsonschema:"topic name"`
	Partition *int32 `json:"partition,omitempty" jsonschema:"partition to read (omit for every partition)"`
	Mode      string `json:"mode,omitempty" jsonschema:"start position: earliest, latest (default), or offset"`
	Offset    int64  `json:"offset,omitempty" jsonschema:"starting offset, required when mode is offset"`
	Limit     int    `json:"limit,omitempty" jsonschema:"max records to return (default 10)"`
}

func registerMessage(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "message_peek",
		Description: "Read up to Limit records from a Kafka topic WITHOUT joining a consumer group — " +
			"it can never disturb a real consumer's offset. Stops at Limit records or a connection " +
			"timeout, whichever comes first; a short read on timeout is normal, not an error.",
	}, bin, func(in MessagePeekInput) []string {
		args := []string{"message", "peek", in.Topic}
		// Partition 0 and Offset 0 are both valid real values, not "unset"
		// sentinels — appendInt/appendInt64's zero-skip semantics would
		// silently drop them, so they're gated explicitly here instead
		// (Partition on pointer non-nil-ness, Offset on Mode == "offset",
		// matching the CLI's own only-meaningful-in-offset-mode flag).
		if in.Partition != nil {
			args = append(args, "--partition", strconv.Itoa(int(*in.Partition)))
		}
		args = appendStr(args, "--mode", in.Mode)
		if in.Mode == "offset" {
			args = append(args, "--offset", strconv.FormatInt(in.Offset, 10))
		}
		args = appendInt(args, "--limit", in.Limit)
		return args
	})
}
