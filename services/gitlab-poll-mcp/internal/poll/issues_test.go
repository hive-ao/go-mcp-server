// @author Seok Kyun. Choi.
// @since 2026-07-19
package poll

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sdkgitlab "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/xanzy/go-gitlab"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

// newTestGitLabClient returns a *gitlab.Client pointed at server — the SDK's
// NewClient takes the host directly, so no client mutation is needed.
func newTestGitLabClient(t *testing.T, server *httptest.Server) *gitlab.Client {
	t.Helper()
	client, err := sdkgitlab.NewClient(server.URL, "token", 5)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	return client
}

func mustParseTime(t *testing.T, s string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("parse time %q: %v", s, err)
	}
	return parsed
}

func issueJSON(iid int, updatedAt, title string) map[string]any {
	return map[string]any{
		// xanzy/go-gitlab's Issue.UnmarshalJSON dereferences reflect.TypeOf(raw["id"])
		// unconditionally, which panics if "id" is absent (nil) — id must always be set.
		"id":         1000 + iid,
		"iid":        iid,
		"title":      title,
		"state":      "opened",
		"updated_at": updatedAt,
	}
}

func writeJSONArray(t *testing.T, w http.ResponseWriter, items []map[string]any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		t.Fatalf("encode response: %v", err)
	}
}

func TestIssuesPollFetchesAndAdvancesCursor(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/projects/myproject/issues", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("updated_after"); got != "" {
			t.Errorf("updated_after = %q, want empty on first poll", got)
		}
		writeJSONArray(t, w, []map[string]any{
			issueJSON(1, "2026-07-19T10:00:00Z", "first"),
			issueJSON(2, "2026-07-19T10:10:00Z", "second"),
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewIssuesPoll(newTestGitLabClient(t, server), "myproject", "src", "issue_changed")

	events, next, err := pollFn(context.Background(), store.Cursor{})
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2", len(events))
	}
	if events[0].Source != "src" || events[0].Type != "issue_changed" {
		t.Errorf("events[0] = %+v, want Source=src Type=issue_changed", events[0])
	}

	wantCursor := encodeCursor(mustParseTime(t, "2026-07-19T10:10:00Z"), 2)
	if next.Value != wantCursor {
		t.Errorf("next cursor = %q, want %q", next.Value, wantCursor)
	}
}

func TestIssuesPollSendsUpdatedAfterFilterAfterFirstPoll(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/projects/myproject/issues", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("updated_after"); got == "" {
			t.Error("updated_after was not sent on a subsequent poll")
		}
		writeJSONArray(t, w, nil)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewIssuesPoll(newTestGitLabClient(t, server), "myproject", "src", "issue_changed")
	cursor := store.Cursor{Value: encodeCursor(mustParseTime(t, "2026-07-19T10:00:00Z"), 1)}

	if _, _, err := pollFn(context.Background(), cursor); err != nil {
		t.Fatalf("poll error = %v", err)
	}
}

func TestIssuesPollPaginates(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v4/projects/myproject/issues", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			writeJSONArray(t, w, []map[string]any{issueJSON(2, "2026-07-19T10:05:00Z", "page2")})
			return
		}
		w.Header().Set("X-Next-Page", "2")
		writeJSONArray(t, w, []map[string]any{issueJSON(1, "2026-07-19T10:00:00Z", "page1")})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewIssuesPoll(newTestGitLabClient(t, server), "myproject", "src", "issue_changed")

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
	mux.HandleFunc("/api/v4/projects/myproject/issues", func(w http.ResponseWriter, r *http.Request) {
		writeJSONArray(t, w, []map[string]any{
			issueJSON(1, "2026-07-19T10:00:00Z", "already seen"),
			issueJSON(2, "2026-07-19T10:00:00Z", "new, same timestamp"),
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewIssuesPoll(newTestGitLabClient(t, server), "myproject", "src", "issue_changed")
	cursor := store.Cursor{Value: encodeCursor(mustParseTime(t, "2026-07-19T10:00:00Z"), 1)}

	events, _, err := pollFn(context.Background(), cursor)
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("len(events) = %d, want 1 (issue !1 already processed)", len(events))
	}
}
