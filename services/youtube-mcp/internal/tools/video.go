// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// VideoListInput is the input for the video_list tool.
type VideoListInput struct {
	Playlist string `json:"playlist,omitempty" jsonschema:"list the videos of this playlist ID; omit for your own uploads"`
	Limit    int    `json:"limit,omitempty" jsonschema:"max videos (default 25, max 200)"`
	Profile  string `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

// VideoViewInput is the input for the video_view tool.
type VideoViewInput struct {
	ID      string `json:"id" jsonschema:"video ID"`
	Profile string `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

// VideoUploadInput is the input for the video_upload tool.
type VideoUploadInput struct {
	File        string   `json:"file" jsonschema:"absolute local path of the video file"`
	Title       string   `json:"title" jsonschema:"video title"`
	Description string   `json:"description,omitempty" jsonschema:"video description"`
	Tags        []string `json:"tags,omitempty" jsonschema:"tags"`
	Privacy     string   `json:"privacy,omitempty" jsonschema:"private (default), unlisted or public. Use public ONLY when the user explicitly asked to publish"`
	Category    string   `json:"category,omitempty" jsonschema:"YouTube category ID (default 22)"`
	PublishAt   string   `json:"publish_at,omitempty" jsonschema:"scheduled publish time, RFC 3339; the video is uploaded as private and cannot be combined with privacy unlisted/public"`
	Profile     string   `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

// VideoUpdateInput is the input for the video_update tool. Pointer fields
// distinguish "leave unchanged" (omitted) from "clear" (empty value).
type VideoUpdateInput struct {
	ID          string    `json:"id" jsonschema:"video ID"`
	Title       string    `json:"title,omitempty" jsonschema:"new title"`
	Description *string   `json:"description,omitempty" jsonschema:"new description; empty string clears it; omit to leave unchanged"`
	Tags        *[]string `json:"tags,omitempty" jsonschema:"new tags; empty array clears them; omit to leave unchanged"`
	Privacy     string    `json:"privacy,omitempty" jsonschema:"private, unlisted or public. Use public ONLY when the user explicitly asked to publish"`
	PublishAt   string    `json:"publish_at,omitempty" jsonschema:"scheduled publish time, RFC 3339 (the video becomes private until then)"`
	Profile     string    `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

// VideoThumbnailInput is the input for the video_thumbnail_set tool.
type VideoThumbnailInput struct {
	ID      string `json:"id" jsonschema:"video ID"`
	File    string `json:"file" jsonschema:"absolute local path of the image file"`
	Profile string `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

func registerVideo(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "video_list",
		Description: "List your uploaded videos (or a playlist's videos) with title, privacy and stats; descriptions are cut to 200 characters — use video_view for the full text",
	}, bin, func(in VideoListInput) []string {
		args := []string{"video", "list"}
		args = appendStr(args, "--playlist", in.Playlist)
		args = appendInt(args, "--limit", in.Limit)
		return appendStr(args, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "video_view",
		Description: "Show one video's title, full description, tags, privacy status and statistics",
	}, bin, func(in VideoViewInput) []string {
		return appendStr([]string{"video", "view", in.ID}, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "video_upload",
		Description: "Upload a local video file to the channel. The video is uploaded as PRIVATE unless privacy is set; choose public only when the user explicitly asked to publish. " +
			"Costs about 1,600 quota units (daily default 10,000, so roughly 6 uploads/day). Confirm title and privacy with the user first. Large files take a while; there is no timeout.",
	}, bin, func(in VideoUploadInput) []string {
		privacy := in.Privacy
		if privacy == "" && in.PublishAt == "" {
			privacy = "private"
		}
		args := []string{"video", "upload", in.File, "--title", in.Title}
		args = appendStr(args, "--description", in.Description)
		args = appendStr(args, "--tags", strings.Join(in.Tags, ","))
		args = appendStr(args, "--privacy", privacy)
		args = appendStr(args, "--category", in.Category)
		args = appendStr(args, "--publish-at", in.PublishAt)
		return appendStr(args, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "video_update",
		Description: "Update a video's title, description, tags, privacy or scheduled publish time. Only the fields you pass change. Changing privacy to public publishes the video — do that only when the user explicitly asked.",
	}, bin, func(in VideoUpdateInput) []string {
		args := []string{"video", "update", in.ID}
		args = appendStr(args, "--title", in.Title)
		args = appendPtr(args, "--description", in.Description)
		if in.Tags != nil {
			tags := strings.Join(*in.Tags, ",")
			args = appendPtr(args, "--tags", &tags)
		}
		args = appendStr(args, "--privacy", in.Privacy)
		args = appendStr(args, "--publish-at", in.PublishAt)
		return appendStr(args, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "video_thumbnail_set",
		Description: "Set a video's thumbnail from a local image file",
	}, bin, func(in VideoThumbnailInput) []string {
		return appendStr([]string{"video", "thumbnail", in.ID, in.File}, "--profile", in.Profile)
	})
}
