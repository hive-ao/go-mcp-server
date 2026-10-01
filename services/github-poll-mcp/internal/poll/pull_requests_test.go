// @author Seok Kyun. Choi.
// @since 2026-07-19
package poll

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

func prJSON(number int, updatedAt, title string) map[string]any {
	return map[string]any{
		"number":     number,
		"title":      title,
		"state":      "open",
		"updated_at": updatedAt,
	}
}

func TestPullRequestsPollFetchesAndAdvancesCursor(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/pulls", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("sort"); got != "updated" {
			t.Errorf("sort = %q, want updated", got)
		}
		if got := r.URL.Query().Get("direction"); got != "desc" {
			t.Errorf("direction = %q, want desc", got)
		}
		// newest-first
		writeJSONArray(t, w, []map[string]any{
			prJSON(3, "2026-07-19T10:10:00Z", "third"),
			prJSON(2, "2026-07-19T10:05:00Z", "second"),
			prJSON(1, "2026-07-19T10:00:00Z", "first"),
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewPullRequestsPoll(newTestGitHubClient(t, server), "o", "r", "src", "pr_changed")

	events, next, err := pollFn(context.Background(), store.Cursor{})
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("len(events) = %d, want 3", len(events))
	}
	// events must be chronological (oldest first) even though the API
	// returned newest-first.
	if events[0].OccurredAt.After(events[1].OccurredAt) || events[1].OccurredAt.After(events[2].OccurredAt) {
		t.Errorf("events not in chronological order: %v", events)
	}

	wantCursor := encodeCursor(mustParseTime(t, "2026-07-19T10:10:00Z"), 3)
	if next.Value != wantCursor {
		t.Errorf("next cursor = %q, want %q", next.Value, wantCursor)
	}
}

func TestPullRequestsPollStopsAtCursorWithoutPagingFurther(t *testing.T) {
	pageCalls := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/pulls", func(w http.ResponseWriter, r *http.Request) {
		pageCalls++
		if r.URL.Query().Get("page") == "2" {
			t.Fatal("should not have paged past the cursor boundary")
		}
		w.Header().Set("Link", fmt.Sprintf(`<%s?page=2>; rel="next"`, r.URL.Path))
		writeJSONArray(t, w, []map[string]any{
			prJSON(3, "2026-07-19T10:10:00Z", "new"),
			prJSON(2, "2026-07-19T10:00:00Z", "already processed"), // == cursor
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewPullRequestsPoll(newTestGitHubClient(t, server), "o", "r", "src", "pr_changed")
	cursor := store.Cursor{Value: encodeCursor(mustParseTime(t, "2026-07-19T10:00:00Z"), 2)}

	events, _, err := pollFn(context.Background(), cursor)
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("len(events) = %d, want 1 (only PR #3 is newer than the cursor)", len(events))
	}
	if pageCalls != 1 {
		t.Errorf("pageCalls = %d, want 1 (should stop before fetching page 2)", pageCalls)
	}
}

func TestPullRequestsPollReturnsUnchangedCursorWhenNothingNew(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/pulls", func(w http.ResponseWriter, r *http.Request) {
		writeJSONArray(t, w, []map[string]any{
			prJSON(1, "2026-07-19T09:00:00Z", "old"),
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewPullRequestsPoll(newTestGitHubClient(t, server), "o", "r", "src", "pr_changed")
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
