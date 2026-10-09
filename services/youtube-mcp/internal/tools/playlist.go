// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// PlaylistListInput is the input for the playlist_list tool.
type PlaylistListInput struct {
	Channel string `json:"channel,omitempty" jsonschema:"list this channel ID's playlists; omit for your own"`
	Limit   int    `json:"limit,omitempty" jsonschema:"max playlists (default 25, max 200)"`
	Profile string `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

// PlaylistViewInput is the input for the playlist_view tool.
type PlaylistViewInput struct {
	ID      string `json:"id" jsonschema:"playlist ID"`
	Limit   int    `json:"limit,omitempty" jsonschema:"max items (default 25, max 200)"`
	Profile string `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

// PlaylistCreateInput is the input for the playlist_create tool.
type PlaylistCreateInput struct {
	Title       string `json:"title" jsonschema:"playlist title"`
	Description string `json:"description,omitempty" jsonschema:"playlist description"`
	Privacy     string `json:"privacy,omitempty" jsonschema:"private (default), unlisted or public. Use public ONLY when the user explicitly asked"`
	Profile     string `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

// PlaylistUpdateInput is the input for the playlist_update tool.
type PlaylistUpdateInput struct {
	ID          string  `json:"id" jsonschema:"playlist ID"`
	Title       string  `json:"title,omitempty" jsonschema:"new title"`
	Description *string `json:"description,omitempty" jsonschema:"new description; empty string clears it; omit to leave unchanged"`
	Privacy     string  `json:"privacy,omitempty" jsonschema:"private, unlisted or public. Use public ONLY when the user explicitly asked"`
	Profile     string  `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

// PlaylistItemAddInput is the input for the playlist_item_add tool.
type PlaylistItemAddInput struct {
	Playlist string `json:"playlist" jsonschema:"playlist ID"`
	Video    string `json:"video" jsonschema:"video ID to add"`
	Profile  string `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

func registerPlaylist(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "playlist_list",
		Description: "List your playlists (or another channel's)",
	}, bin, func(in PlaylistListInput) []string {
		args := []string{"playlist", "list"}
		args = appendStr(args, "--channel", in.Channel)
		args = appendInt(args, "--limit", in.Limit)
		return appendStr(args, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "playlist_view",
		Description: "Show a playlist's details and its items",
	}, bin, func(in PlaylistViewInput) []string {
		args := appendInt([]string{"playlist", "view", in.ID}, "--limit", in.Limit)
		return appendStr(args, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "playlist_create",
		Description: "Create a playlist (private by default; public only when the user explicitly asked). About 50 quota units.",
	}, bin, func(in PlaylistCreateInput) []string {
		privacy := in.Privacy
		if privacy == "" {
			privacy = "private"
		}
		args := []string{"playlist", "create", "--title", in.Title}
		args = appendStr(args, "--description", in.Description)
		args = appendStr(args, "--privacy", privacy)
		return appendStr(args, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "playlist_update",
		Description: "Update a playlist's title, description or privacy. Only the fields you pass change.",
	}, bin, func(in PlaylistUpdateInput) []string {
		args := []string{"playlist", "update", in.ID}
		args = appendStr(args, "--title", in.Title)
		args = appendPtr(args, "--description", in.Description)
		args = appendStr(args, "--privacy", in.Privacy)
		return appendStr(args, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "playlist_item_add",
		Description: "Add a video to a playlist (add only; items are never removed)",
	}, bin, func(in PlaylistItemAddInput) []string {
		return appendStr([]string{"playlist", "add", in.Playlist, in.Video}, "--profile", in.Profile)
	})
}
