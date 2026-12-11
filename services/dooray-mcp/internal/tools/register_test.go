// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newFakeDoorayCLI writes a shell script standing in for the real
// dooray-cli binary: "post get 1" returns a canned success envelope, "post
// create" echoes back the temp markdown file's content (to verify
// RegisterCLIToolWithTempFile wrote it correctly), "drive file upload"
// echoes back the named temp file's base name and content (to verify
// RegisterCLIToolWithNamedFile preserves the given file name, unlike the
// fixed "climcp-*.md" name RunWithTempFile uses), "drive file download"
// writes fixed content to the path following --output (to verify
// RegisterCLIToolWithOutputFile reads it back), and anything else returns a
// structured error envelope — mirroring --agent --json output.
func newFakeDoorayCLI(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "dooray-cli")
	script := `#!/bin/sh
case "$1 $2 $3" in
  "post get 1") echo '{"status":"success","data":{"taskNumber":"1","subject":"hello"}}' ;;
  "member search --name") echo "{\"status\":\"success\",\"data\":{\"args\":\"$*\"}}" ;;
  "messenger message list") echo "{\"status\":\"success\",\"data\":{\"args\":\"$*\"}}" ;;
  "messenger channel list") echo "{\"status\":\"success\",\"data\":{\"args\":\"$*\"}}" ;;
  "drive file upload")
    last=""
    for arg in "$@"; do
      case "$arg" in
        --drive-id|--project|--parent|--agent|--json|PROJ) ;;
        *) last="$arg" ;;
      esac
    done
    name=$(basename "$last")
    content=$(cat "$last")
    echo "{\"status\":\"success\",\"data\":{\"name\":\"$name\",\"content\":\"$content\"}}"
    ;;
  "drive file download")
    out=""
    prev=""
    for arg in "$@"; do
      if [ "$prev" = "--output" ]; then
        out="$arg"
      fi
      prev="$arg"
    done
    printf 'downloaded-bytes' > "$out"
    echo '{"status":"success","data":{"fileId":"f1","bytes":16}}'
    ;;
  *)
    if [ "$1 $2" = "post create" ]; then
      last=""
      for arg in "$@"; do
        case "$arg" in
          --project|--agent|--json) ;;
          *) last="$arg" ;;
        esac
      done
      content=$(cat "$last" | tr '\n' ' ')
      echo "{\"status\":\"success\",\"data\":{\"postId\":\"P1\",\"args\":\"$*\",\"content\":\"$content\"}}"
    else
      echo '{"status":"error","error":{"code":"404","message":"not found"}}'
      exit 4
    fi
    ;;
esac
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake CLI script: %v", err)
	}
	return path
}

func TestRegisterAll_ListToolsAndCallTool(t *testing.T) {
	bin := newFakeDoorayCLI(t)

	server := mcp.NewServer(&mcp.Implementation{Name: "dooray-mcp-test", Version: "test"}, nil)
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

	t.Run("lists the full whitelist", func(t *testing.T) {
		listResult, err := session.ListTools(ctx, nil)
		if err != nil {
			t.Fatalf("ListTools() error: %v", err)
		}
		const wantCount = 61
		if len(listResult.Tools) != wantCount {
			t.Errorf("ListTools() returned %d tools, want %d", len(listResult.Tools), wantCount)
		}
	})

	t.Run("only read tools carry readOnlyHint", func(t *testing.T) {
		listResult, err := session.ListTools(ctx, nil)
		if err != nil {
			t.Fatalf("ListTools() error: %v", err)
		}
		readOnly := map[string]bool{}
		for _, tool := range listResult.Tools {
			if tool.Annotations != nil && tool.Annotations.ReadOnlyHint {
				readOnly[tool.Name] = true
			}
		}
		for _, name := range []string{"messenger_message_list", "messenger_channel_list", "post_list", "post_get", "wiki_get", "member_search", "drive_file_download"} {
			if !readOnly[name] {
				t.Errorf("%s should carry readOnlyHint", name)
			}
		}
		for _, name := range []string{"messenger_send", "messenger_dm", "post_create", "post_update", "post_delete", "post_done", "drive_file_upload", "tag_create", "post_comment_create", "post_comment_delete"} {
			if readOnly[name] {
				t.Errorf("%s must not carry readOnlyHint", name)
			}
		}
	})

	t.Run("messenger_message_list passes channel and the optional flags", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "messenger_message_list",
			Arguments: map[string]any{"channel_id": "C1", "size": 5, "since": "2026-12-01T00:00:00Z"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		text := firstText(t, callResult)
		if !strings.Contains(text, "messenger message list C1 --size 5 --since 2026-12-01T00:00:00Z") {
			t.Errorf("unexpected CLI args: %s", text)
		}
	})

	t.Run("a plain tool shells out and returns the CLI's data", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "post_get",
			Arguments: map[string]any{"project": "PROJ", "id": "1"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		text := firstText(t, callResult)
		var data map[string]any
		if err := json.Unmarshal([]byte(text), &data); err != nil {
			t.Fatalf("failed to unmarshal tool result: %v", err)
		}
		if data["subject"] != "hello" {
			t.Errorf("CallTool() data[subject] = %v, want %q", data["subject"], "hello")
		}
	})

	t.Run("a temp-file-backed tool passes subject via --subject and writes the body only", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name: "post_create",
			Arguments: map[string]any{
				"project": "PROJ",
				"subject": "새 업무",
				"body":    "## 소제목\n본문 내용",
			},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		text := firstText(t, callResult)
		var data struct {
			Args    string `json:"args"`
			Content string `json:"content"`
		}
		if err := json.Unmarshal([]byte(text), &data); err != nil {
			t.Fatalf("CallTool() data = %s, not JSON: %v", text, err)
		}
		if !strings.Contains(data.Args, "--subject 새 업무") {
			t.Errorf("args = %q, want --subject 새 업무", data.Args)
		}
		if strings.Contains(data.Content, "# 새 업무") || !strings.HasPrefix(data.Content, "## 소제목") {
			t.Errorf("content = %q, want body only without a title H1", data.Content)
		}
	})

	t.Run("a named-file-backed tool preserves the given file name", func(t *testing.T) {
		content := base64.StdEncoding.EncodeToString([]byte("hello file"))
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name: "drive_file_upload",
			Arguments: map[string]any{
				"project":        "PROJ",
				"file_name":      "report.pdf",
				"content_base64": content,
			},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		text := firstText(t, callResult)
		var data struct {
			Name    string `json:"name"`
			Content string `json:"content"`
		}
		if err := json.Unmarshal([]byte(text), &data); err != nil {
			t.Fatalf("failed to unmarshal tool result: %v", err)
		}
		if data.Name != "report.pdf" {
			t.Errorf("CallTool() data.name = %q, want %q (RunWithNamedFile should preserve it, unlike the temp-file tool's fixed name)", data.Name, "report.pdf")
		}
		if data.Content != "hello file" {
			t.Errorf("CallTool() data.content = %q, want %q", data.Content, "hello file")
		}
	})

	t.Run("an output-file-backed tool returns the downloaded content as base64", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "drive_file_download",
			Arguments: map[string]any{"file_id": "f1"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		text := firstText(t, callResult)
		var data struct {
			Meta          json.RawMessage `json:"meta"`
			ContentBase64 string          `json:"content_base64"`
		}
		if err := json.Unmarshal([]byte(text), &data); err != nil {
			t.Fatalf("failed to unmarshal tool result: %v", err)
		}
		decoded, err := base64.StdEncoding.DecodeString(data.ContentBase64)
		if err != nil {
			t.Fatalf("failed to decode content_base64: %v", err)
		}
		if string(decoded) != "downloaded-bytes" {
			t.Errorf("CallTool() decoded content = %q, want %q", decoded, "downloaded-bytes")
		}
		if !strings.Contains(string(data.Meta), `"fileId":"f1"`) {
			t.Errorf("CallTool() meta = %s, want it to contain the CLI's fileId", data.Meta)
		}
	})

	t.Run("member_search passes only the given filters", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "member_search",
			Arguments: map[string]any{"name": "양진혁"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		text := firstText(t, callResult)
		if !strings.Contains(text, "member search --name 양진혁") || strings.Contains(text, "--email") {
			t.Errorf("CallTool() data = %s, want only --name to be passed", text)
		}
	})

	t.Run("messenger_channel_list adds --with-names only when asked", func(t *testing.T) {
		for _, tc := range []struct {
			args map[string]any
			want string
		}{
			{map[string]any{}, `"args":"messenger channel list --agent --json"`},
			{map[string]any{"with_names": true}, "--with-names"},
		} {
			callResult, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "messenger_channel_list", Arguments: tc.args})
			if err != nil {
				t.Fatalf("CallTool() error: %v", err)
			}
			if text := firstText(t, callResult); !strings.Contains(text, tc.want) {
				t.Errorf("args %v: data = %s, want it to contain %q", tc.args, text, tc.want)
			}
		}
	})

	t.Run("delete tools are always refused without shelling out", func(t *testing.T) {
		callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "post_delete",
			Arguments: map[string]any{"project": "PROJ", "id": "1"},
		})
		if err != nil {
			t.Fatalf("CallTool() error: %v", err)
		}
		if !callResult.IsError {
			t.Fatal("CallTool() IsError = false, want true for post_delete")
		}
		text := firstText(t, callResult)
		// The fake CLI only ever answers "success" or "not found" — this
		// message can only have come from the refusal handler itself.
		if !strings.Contains(text, "post_done") {
			t.Errorf("CallTool() text = %q, want it to explain the post_done alternative", text)
		}
	})
}

func firstText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	if len(result.Content) == 0 {
		t.Fatal("CallTool() returned no content")
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("CallTool() content[0] type = %T, want *mcp.TextContent", result.Content[0])
	}
	return text.Text
}
