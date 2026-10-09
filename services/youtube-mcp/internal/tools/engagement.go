// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// CommentListInput is the input for the comment_list tool.
type CommentListInput struct {
	Video   string `json:"video" jsonschema:"video ID"`
	Limit   int    `json:"limit,omitempty" jsonschema:"max comments (default 25, max 200)"`
	Profile string `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

// CommentReplyInput is the input for the comment_reply tool.
type CommentReplyInput struct {
	CommentID string `json:"comment_id" jsonschema:"ID of the comment to reply to"`
	Text      string `json:"text" jsonschema:"reply text"`
	Profile   string `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

// CaptionListInput is the input for the caption_list tool.
type CaptionListInput struct {
	Video   string `json:"video" jsonschema:"video ID"`
	Profile string `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

// CaptionUploadInput is the input for the caption_upload tool.
type CaptionUploadInput struct {
	Video    string `json:"video" jsonschema:"video ID"`
	File     string `json:"file" jsonschema:"absolute local path of the caption file (srt, vtt, ...)"`
	Language string `json:"language" jsonschema:"BCP-47 language code, e.g. ko"`
	Name     string `json:"name,omitempty" jsonschema:"track name"`
	Draft    bool   `json:"draft,omitempty" jsonschema:"upload as a private draft"`
	Profile  string `json:"profile,omitempty" jsonschema:"youtube-cli profile (channel) to use; omit for the default profile"`
}

func registerEngagement(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "comment_list",
		Description: "List a video's top-level comments",
	}, bin, func(in CommentListInput) []string {
		args := appendInt([]string{"comment", "list", in.Video}, "--limit", in.Limit)
		return appendStr(args, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "comment_reply",
		Description: "Post a public reply to a comment as the channel. The reply is visible immediately and cannot be removed by this server — confirm the text with the user first.",
	}, bin, func(in CommentReplyInput) []string {
		args := []string{"comment", "reply", in.CommentID, "--text", in.Text}
		return appendStr(args, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "caption_list",
		Description: "List a video's caption tracks",
	}, bin, func(in CaptionListInput) []string {
		return appendStr([]string{"caption", "list", in.Video}, "--profile", in.Profile)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "caption_upload",
		Description: "Upload a caption file as a new track of a video (about 400 quota units)",
	}, bin, func(in CaptionUploadInput) []string {
		args := []string{"caption", "upload", in.Video, in.File, "--language", in.Language}
		args = appendStr(args, "--name", in.Name)
		if in.Draft {
			args = append(args, "--draft")
		}
		return appendStr(args, "--profile", in.Profile)
	})
}
