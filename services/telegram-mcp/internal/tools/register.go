// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// RegisterAll registers every telegram-mcp tool on server, each invoking the
// telegram-cli binary at bin. telegram-cli covers two APIs: the Bot API (bot
// token; `bot_*`, `api`) and the account API over MTProto (api id/hash and a
// login session; `user_*`, `auth_status`). Every tool takes an optional
// `profile`.
//
// `auth login` and `config init` are not tools: login is interactive (phone,
// code, 2FA password) and a person runs it once in a terminal; `config` carries
// secrets and is the Hive settings contract, not an AI action. Irreversible
// commands (`bot_delete`, `auth_logout`) call the CLI, which refuses them
// unless a person allowed them in ~/.config/hive-cli/allow.yaml.
func RegisterAll(s *mcp.Server, bin string) {
	registerBot(s, bin)
	registerBotChat(s, bin)
	registerUser(s, bin)
	registerMisc(s, bin)
}
