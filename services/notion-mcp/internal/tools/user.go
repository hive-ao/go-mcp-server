// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// UserListInput is the input for the user_list tool.
type UserListInput struct {
	climcp.ProfileInput
	Paging
}

// UserGetInput is the input for the user_get tool.
type UserGetInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"user ID (a person or a bot)"`
}

// UserMeInput is the input for the user_me tool.
type UserMeInput struct {
	climcp.ProfileInput
}

func registerUser(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "user_list",
		Description: "List the users (people and bots) of the Notion workspace. Emails appear only if the integration has the user information capability.",
	}, bin, func(in UserListInput) (call, error) {
		f := flags{}
		in.Paging.apply(&f)
		return call{args: append([]string{"user", "list"}, f...)}, nil
	})

	register(s, &mcp.Tool{
		Name:        "user_get",
		Description: "Show one Notion user (a person or a bot).",
	}, bin, func(in UserGetInput) (call, error) {
		id, err := need("id", in.ID)
		return call{args: []string{"user", "get"}, positional: []string{id}}, err
	})

	register(s, &mcp.Tool{
		Name:        "user_me",
		Description: "Show the bot user of the token in use and the workspace it belongs to.",
	}, bin, func(in UserMeInput) (call, error) {
		return call{args: []string{"user", "me"}}, nil
	})
}
