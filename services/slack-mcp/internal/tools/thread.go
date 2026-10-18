// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ThreadViewInput is the input for the thread_view tool.
type ThreadViewInput struct {
	climcp.ProfileInput
	Channel  string `json:"channel" jsonschema:"channel ID"`
	ThreadTS string `json:"thread_ts" jsonschema:"timestamp of the thread's parent message"`
}

func registerThread(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "thread_view",
		Description: "List every reply in a Slack thread. The first element is the thread's " +
			"parent message, not a reply — this is Slack's own API behavior",
	}, bin, func(in ThreadViewInput) []string {
		return []string{"thread", "view", in.Channel, in.ThreadTS}
	})
}
