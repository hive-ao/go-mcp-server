// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ChannelViewInput is the input for the channel_view tool.
type ChannelViewInput struct {
	ChannelID string `json:"channel_id,omitempty" jsonschema:"channel ID; omit for your own channel"`
	Profile   string `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

// SearchInput is the input for the search tool.
type SearchInput struct {
	Query   string `json:"query" jsonschema:"search text"`
	Channel string `json:"channel,omitempty" jsonschema:"only search inside this channel ID"`
	Type    string `json:"type,omitempty" jsonschema:"video, channel or playlist (omit for all)"`
	Limit   int    `json:"limit,omitempty" jsonschema:"max results (default 25, max 200)"`
	Profile string `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

func registerChannel(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "channel_view",
		Description: "Show a channel's subscriber, view and video counts and its uploads playlist. Without channel_id it shows your own channel. If it fails with an auth error, a human must run `youtube-cli auth login` in a terminal.",
	}, bin, func(in ChannelViewInput) []string {
		args := []string{"channel", "view"}
		if in.ChannelID != "" {
			args = append(args, in.ChannelID)
		}
		return appendStr(args, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "search",
		Description: "Search YouTube for videos, channels or playlists. Costs 100 quota units per call (daily default 10,000) — prefer video_list for your own videos.",
	}, bin, func(in SearchInput) []string {
		args := []string{"search", in.Query}
		args = appendStr(args, "--channel", in.Channel)
		args = appendStr(args, "--type", in.Type)
		args = appendInt(args, "--limit", in.Limit)
		return appendStr(args, "--profile", in.Profile)
	})
}
