// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// APIInput is the input for the api tool.
type APIInput struct {
	climcp.ProfileInput
	Method string   `json:"method" jsonschema:"Bot API method name, e.g. getChat"`
	Fields []string `json:"fields,omitempty" jsonschema:"method parameters as key=value strings (nested values as a JSON string)"`
}

// AuthStatusInput is the input for the auth_status tool.
type AuthStatusInput struct{ climcp.ProfileInput }

// AuthLogoutInput is the input for the auth_logout tool.
type AuthLogoutInput struct{ climcp.ProfileInput }

// ProfileListInput is the input for the profile_list tool.
type ProfileListInput struct{}

func registerMisc(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "api",
		Description: "Call any Telegram Bot API method by name. get* (read) methods run as is; every other method (sendPoll, banChatMember …) runs only if a person allowed `api <method>` in " +
			"~/.config/hive-cli/allow.yaml, otherwise the CLI refuses (code not_allowed). delete*, logOut and close never open. Prefer the typed bot_* tools when one exists",
	}, bin, func(in APIInput) []string {
		args := []string{"api"}
		args = appendEach(args, "--field", in.Fields)
		return positional(args, in.Method)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "auth_status",
		Description: "Which credentials the profile holds (bot token, api id/hash, session — set or not, never the values) and whether the account session is logged in. Login itself is interactive: a person runs `telegram-cli auth login` once in a terminal",
	}, bin, func(in AuthStatusInput) []string {
		return []string{"auth", "status"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "auth_logout",
		Description: "End the account's login session on Telegram's server (auth.logOut). Closed by default — irreversible, so it runs only if a person allowed `auth logout` in " +
			"~/.config/hive-cli/allow.yaml; otherwise the CLI refuses (code not_allowed). Never edit that file yourself; relay the refusal",
	}, bin, func(in AuthLogoutInput) []string {
		return []string{"auth", "logout"}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "profile_list",
		Description: "List the configured telegram-cli profiles (name, which is the default, and whether a bot token, api id/hash and session are set — never the values). A profile is one bot and/or account. Every other tool takes an optional `profile` input; omit it for the default profile.",
	}, bin, func(in ProfileListInput) []string {
		return []string{"config", "profile", "list"}
	})
}
