// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newFakeYouTubeCLI writes a shell script standing in for youtube-cli: it
// echoes its own arguments back as the success data, so tests can assert
// argument assembly.
func newFakeYouTubeCLI(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "youtube-cli")
	script := `#!/bin/sh
printf '{"status":"success","data":{"args":"%s"}}\n' "$*"
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func connect(t *testing.T, bin string) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "youtube-mcp-test", Version: "test"}, nil)
	RegisterAll(server, bin)

	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, t1, nil); err != nil {
		t.Fatalf("server.Connect() error: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	session, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatalf("client.Connect() error: %v", err)
	}
	return session
}

func TestRegisterAll_ListTools(t *testing.T) {
	session := connect(t, newFakeYouTubeCLI(t))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error: %v", err)
	}
	want := map[string]bool{
		"channel_view": true, "search": true,
		"video_list": true, "video_view": true, "video_upload": true, "video_update": true, "video_thumbnail_set": true,
		"playlist_list": true, "playlist_view": true, "playlist_create": true, "playlist_update": true, "playlist_item_add": true,
		"comment_list": true, "comment_reply": true, "caption_list": true, "caption_upload": true,
		"analytics_report": true,
		"video_delete":     true, "playlist_delete": true, "playlist_item_remove": true, "comment_delete": true, "caption_delete": true,
	}
	if len(res.Tools) != len(want) {
		t.Errorf("ListTools() returned %d tools, want %d", len(res.Tools), len(want))
	}
	for _, tl := range res.Tools {
		if !want[tl.Name] {
			t.Errorf("unexpected tool %q", tl.Name)
		}
	}
}

func TestRegisterAll_ArgumentAssembly(t *testing.T) {
	session := connect(t, newFakeYouTubeCLI(t))

	cases := []struct {
		name string
		tool string
		in   map[string]any
		want string
	}{
		{"channel mine", "channel_view", map[string]any{}, "channel view"},
		{"channel id", "channel_view", map[string]any{"channel_id": "UC1", "profile": "work"}, "channel view UC1 --profile work"},
		{"search", "search", map[string]any{"query": "go cli", "type": "video", "limit": 5}, "search go cli --type video --limit 5"},
		{"video list", "video_list", map[string]any{"playlist": "PL1", "limit": 10}, "video list --playlist PL1 --limit 10"},
		{"video view", "video_view", map[string]any{"id": "v1"}, "video view v1"},
		{
			"upload defaults to private", "video_upload",
			map[string]any{"file": "/tmp/a.mp4", "title": "T"},
			"video upload /tmp/a.mp4 --title T --privacy private",
		},
		{
			"upload full", "video_upload",
			map[string]any{"file": "/tmp/a.mp4", "title": "T", "description": "D", "tags": []string{"go", "cli"}, "privacy": "unlisted", "category": "28"},
			"video upload /tmp/a.mp4 --title T --description D --tags go,cli --privacy unlisted --category 28",
		},
		{
			"upload scheduled has no privacy", "video_upload",
			map[string]any{"file": "/tmp/a.mp4", "title": "T", "publish_at": "2026-10-20T09:00:00+09:00"},
			"video upload /tmp/a.mp4 --title T --publish-at 2026-10-20T09:00:00+09:00",
		},
		{"update unchanged fields omitted", "video_update", map[string]any{"id": "v1", "title": "N"}, "video update v1 --title N"},
		{
			"update clears description and tags", "video_update",
			map[string]any{"id": "v1", "description": "", "tags": []string{}},
			"video update v1 --description  --tags ",
		},
		{"update privacy", "video_update", map[string]any{"id": "v1", "privacy": "public"}, "video update v1 --privacy public"},
		{"thumbnail", "video_thumbnail_set", map[string]any{"id": "v1", "file": "/tmp/t.png"}, "video thumbnail v1 /tmp/t.png"},
		{"playlist list", "playlist_list", map[string]any{"channel": "UC1"}, "playlist list --channel UC1"},
		{"playlist view", "playlist_view", map[string]any{"id": "PL1", "limit": 3}, "playlist view PL1 --limit 3"},
		{"playlist create defaults to private", "playlist_create", map[string]any{"title": "P"}, "playlist create --title P --privacy private"},
		{"playlist update", "playlist_update", map[string]any{"id": "PL1", "title": "N", "description": "D"}, "playlist update PL1 --title N --description D"},
		{"playlist add", "playlist_item_add", map[string]any{"playlist": "PL1", "video": "v1"}, "playlist add PL1 v1"},
		{"comment list", "comment_list", map[string]any{"video": "v1", "limit": 5}, "comment list v1 --limit 5"},
		{"comment reply", "comment_reply", map[string]any{"comment_id": "c1", "text": "thanks"}, "comment reply c1 --text thanks"},
		{"caption list", "caption_list", map[string]any{"video": "v1"}, "caption list v1"},
		{
			"caption upload", "caption_upload",
			map[string]any{"video": "v1", "file": "/tmp/a.srt", "language": "ko", "name": "Korean", "draft": true},
			"caption upload v1 /tmp/a.srt --language ko --name Korean --draft",
		},
		{
			"analytics", "analytics_report",
			map[string]any{"metrics": []string{"views", "likes"}, "dimensions": []string{"day"}, "start": "2026-10-01", "end": "2026-10-07", "sort": "-views", "limit": 20, "profile": "work"},
			"analytics report --metrics views,likes --dimensions day --start 2026-10-01 --end 2026-10-07 --sort -views --limit 20 --profile work",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: c.tool, Arguments: c.in})
			if err != nil {
				t.Fatalf("CallTool() error: %v", err)
			}
			if res.IsError || len(res.Content) == 0 {
				t.Fatalf("CallTool() failed: %+v", res)
			}
			text, ok := res.Content[0].(*mcp.TextContent)
			if !ok {
				t.Fatalf("content[0] type = %T", res.Content[0])
			}
			var data map[string]any
			if err := json.Unmarshal([]byte(text.Text), &data); err != nil {
				t.Fatalf("unmarshal %q: %v", text.Text, err)
			}
			if got := data["args"]; got != c.want+" --agent --json" {
				t.Errorf("args = %q, want %q", got, c.want+" --agent --json")
			}
		})
	}
}

func TestDeleteTools_Refused(t *testing.T) {
	// A missing binary proves the stubs never execute the CLI.
	session := connect(t, "/nonexistent/youtube-cli")
	for tool, args := range map[string]map[string]any{
		"video_delete":         {"id": "v1"},
		"playlist_delete":      {"id": "PL1"},
		"playlist_item_remove": {"playlist_id": "PL1", "video_id": "v1"},
		"comment_delete":       {"comment_id": "c1"},
		"caption_delete":       {"caption_id": "cap1"},
	} {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
		if err != nil {
			t.Fatalf("%s: CallTool() error: %v", tool, err)
		}
		if !res.IsError {
			t.Errorf("%s must be refused", tool)
		}
	}
}
