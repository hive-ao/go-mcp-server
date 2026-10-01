// @author Seok Kyun. Choi.
// @since 2026-07-19
package poll

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

func mrJSON(iid int, updatedAt, title string) map[string]any {
	return map[string]any{
		// see issueJSON's comment — id must always be set.
		"id":         2000 + iid,
		"iid":        iid,
		"title":      title,
		"state":      "opened",
		"updated_at": updatedAt,
	}
}

func TestMergeRequestsPollFetchesAndAdvancesCursor(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/projects/myproject/merge_requests", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("updated_after"); got != "" {
			t.Errorf("updated_after = %q, want empty on first poll", got)
		}
		writeJSONArray(t, w, []map[string]any{
			mrJSON(1, "2026-07-19T10:00:00Z", "first"),
			mrJSON(2, "2026-07-19T10:10:00Z", "second"),
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewMergeRequestsPoll(newTestGitLabClient(t, server), "myproject", "src", "mr_changed")

	events, next, err := pollFn(context.Background(), store.Cursor{})
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2", len(events))
	}
	if events[0].Source != "src" || events[0].Type != "mr_changed" {
		t.Errorf("events[0] = %+v, want Source=src Type=mr_changed", events[0])
	}

	wantCursor := encodeCursor(mustParseTime(t, "2026-07-19T10:10:00Z"), 2)
	if next.Value != wantCursor {
		t.Errorf("next cursor = %q, want %q", next.Value, wantCursor)
	}
}

func TestMergeRequestsPollPaginates(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/projects/myproject/merge_requests", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			writeJSONArray(t, w, []map[string]any{mrJSON(2, "2026-07-19T10:05:00Z", "page2")})
			return
		}
		w.Header().Set("X-Next-Page", "2")
		writeJSONArray(t, w, []map[string]any{mrJSON(1, "2026-07-19T10:00:00Z", "page1")})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewMergeRequestsPoll(newTestGitLabClient(t, server), "myproject", "src", "mr_changed")

	events, _, err := pollFn(context.Background(), store.Cursor{})
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2 across both pages", len(events))
	}
}

func TestMergeRequestsPollSkipsAlreadySeenAtCursorBoundary(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/projects/myproject/merge_requests", func(w http.ResponseWriter, r *http.Request) {
		writeJSONArray(t, w, []map[string]any{
			mrJSON(1, "2026-07-19T10:00:00Z", "already seen"),
			mrJSON(2, "2026-07-19T10:00:00Z", "new, same timestamp"),
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewMergeRequestsPoll(newTestGitLabClient(t, server), "myproject", "src", "mr_changed")
	cursor := store.Cursor{Value: encodeCursor(mustParseTime(t, "2026-07-19T10:00:00Z"), 1)}

	events, _, err := pollFn(context.Background(), cursor)
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("len(events) = %d, want 1 (MR !1 already processed)", len(events))
	}
}

func TestMergeRequestsPollReturnsUnchangedCursorWhenNoRows(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/projects/myproject/merge_requests", func(w http.ResponseWriter, r *http.Request) {
		writeJSONArray(t, w, nil)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewMergeRequestsPoll(newTestGitLabClient(t, server), "myproject", "src", "mr_changed")
	cursor := store.Cursor{Value: encodeCursor(mustParseTime(t, "2026-07-19T10:00:00Z"), 5)}

	events, next, err := pollFn(context.Background(), cursor)
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("len(events) = %d, want 0", len(events))
	}
	if next != cursor {
		t.Errorf("next cursor = %+v, want unchanged %+v", next, cursor)
	}
}
