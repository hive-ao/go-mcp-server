// @author Seok Kyun. Choi.
// @since 2026-07-19
package poll

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/google/go-github/v69/github"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

// newTestGitHubClient returns a *github.Client whose BaseURL points at
// server, so sdkgithub calls hit the fake handlers instead of api.github.com.
func newTestGitHubClient(t *testing.T, server *httptest.Server) *github.Client {
	t.Helper()
	client := github.NewClient(server.Client())
	u, err := url.Parse(server.URL + "/")
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}
	client.BaseURL = u
	return client
}

func issueJSON(number int, updatedAt, title string, isPR bool) map[string]any {
	m := map[string]any{
		"number":     number,
		"title":      title,
		"state":      "open",
		"updated_at": updatedAt,
	}
	if isPR {
		m["pull_request"] = map[string]any{"url": "https://example.com"}
	}
	return m
}

func writeJSONArray(t *testing.T, w http.ResponseWriter, items []map[string]any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		t.Fatalf("encode response: %v", err)
	}
}

func TestIssuesPollFetchesAndFiltersPullRequestsAndAdvancesCursor(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/issues", func(w http.ResponseWriter, r *http.Request) {
		writeJSONArray(t, w, []map[string]any{
			issueJSON(1, "2026-07-19T10:00:00Z", "first", false),
			issueJSON(2, "2026-07-19T10:05:00Z", "actually a PR", true),
			issueJSON(3, "2026-07-19T10:10:00Z", "second", false),
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewIssuesPoll(newTestGitHubClient(t, server), "o", "r", "myorg/myrepo:issues", "issues_changed")

	events, next, err := pollFn(context.Background(), store.Cursor{})
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2 (PR excluded)", len(events))
	}
	if events[0].Source != "myorg/myrepo:issues" || events[0].Type != "issues_changed" {
		t.Errorf("events[0] = %+v, want Source=myorg/myrepo:issues Type=issues_changed", events[0])
	}
	if next.Value == "" {
		t.Error("cursor was not advanced")
	}

	wantCursor := encodeCursor(mustParseTime(t, "2026-07-19T10:10:00Z"), 3)
	if next.Value != wantCursor {
		t.Errorf("next cursor = %q, want %q", next.Value, wantCursor)
	}
}

func TestIssuesPollPaginates(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/issues", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			writeJSONArray(t, w, []map[string]any{
				issueJSON(2, "2026-07-19T10:05:00Z", "page2", false),
			})
			return
		}
		w.Header().Set("Link", fmt.Sprintf(`<%s?page=2>; rel="next"`, r.URL.Path))
		writeJSONArray(t, w, []map[string]any{
			issueJSON(1, "2026-07-19T10:00:00Z", "page1", false),
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewIssuesPoll(newTestGitHubClient(t, server), "o", "r", "src", "issues_changed")

	events, _, err := pollFn(context.Background(), store.Cursor{})
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2 across both pages", len(events))
	}
}

func TestIssuesPollSkipsAlreadySeenAtCursorBoundary(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/issues", func(w http.ResponseWriter, r *http.Request) {
		// Server-side `since` filter is inclusive, so the already-seen
		// issue #1 (at the exact cursor timestamp) comes back too.
		writeJSONArray(t, w, []map[string]any{
			issueJSON(1, "2026-07-19T10:00:00Z", "already seen", false),
			issueJSON(2, "2026-07-19T10:00:00Z", "new, same timestamp", false),
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewIssuesPoll(newTestGitHubClient(t, server), "o", "r", "src", "issues_changed")
	cursor := store.Cursor{Value: encodeCursor(mustParseTime(t, "2026-07-19T10:00:00Z"), 1)}

	events, _, err := pollFn(context.Background(), cursor)
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("len(events) = %d, want 1 (issue #1 already processed)", len(events))
	}
}

func mustParseTime(t *testing.T, s string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("parse time %q: %v", s, err)
	}
	return parsed
}
