// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DMSendInput is the input for the dm_send tool.
type DMSendInput struct {
	climcp.ProfileInput
	User string `json:"user" jsonschema:"target user's ID"`
	Text string `json:"text" jsonschema:"message text"`
	Code bool   `json:"code,omitempty" jsonschema:"send as a fenced code block"`
}

func registerDM(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "dm_send",
		Description: "Send a direct message to a Slack user — this cannot be undone once sent",
	}, bin, func(in DMSendInput) []string {
		args := []string{"dm", "send", in.User, "--text", in.Text}
		return appendBool(args, "--code", in.Code)
	})
}
