// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// ThreadViewInput is the input for the thread_view tool.
type ThreadViewInput struct {
	Channel  string `json:"channel" jsonschema:"channel ID or name (e.g. C0123ABCD or #general)"`
	ThreadTS string `json:"thread_ts" jsonschema:"timestamp of the thread's parent message"`
	Limit    *int   `json:"limit,omitempty" jsonschema:"number of most recent replies to return (default 20, 0 = all)"`
	Latest   string `json:"latest,omitempty" jsonschema:"only replies before this time (Slack ts, 2h/3d, RFC3339) — use the oldest returned reply's ts to page back"`
	MaxChars *int   `json:"max_chars,omitempty" jsonschema:"truncate each message text to this many characters (default 500, 0 = no truncation)"`
}

func registerThread(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "thread_view",
		Description: "Read a Slack thread: the parent message plus only the most recent replies " +
			"(limit, default 20; the result reports total replies and whether it was truncated). " +
			"The first element is the thread's parent message, not a reply. Read older replies by " +
			"passing latest. To post into the thread use message_reply",
	}, bin, func(in ThreadViewInput) []string {
		args := []string{"thread", "view", in.Channel, in.ThreadTS}
		args = appendIntPtr(args, "--limit", in.Limit)
		args = appendString(args, "--latest", in.Latest)
		return append(args, "--max-chars", strconv.Itoa(maxCharsOrDefault(in.MaxChars)))
	})
}
