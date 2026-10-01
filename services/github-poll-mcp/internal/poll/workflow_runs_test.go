// @author Seok Kyun. Choi.
// @since 2026-07-19
package poll

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

func runJSON(id int64, createdAt, updatedAt string) map[string]any {
	return map[string]any{
		"id":         id,
		"status":     "completed",
		"created_at": createdAt,
		"updated_at": updatedAt,
	}
}

func writeWorkflowRuns(t *testing.T, w http.ResponseWriter, runs []map[string]any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	body := map[string]any{"total_count": len(runs), "workflow_runs": runs}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Fatalf("encode response: %v", err)
	}
}

func TestWorkflowRunsPollOmitsCreatedFilterOnFirstPoll(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/actions/runs", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("created"); got != "" {
			t.Errorf("created query param = %q, want empty on first poll", got)
		}
		writeWorkflowRuns(t, w, []map[string]any{
			runJSON(100, "2026-07-19T10:00:00Z", "2026-07-19T10:01:00Z"),
			runJSON(101, "2026-07-19T10:05:00Z", "2026-07-19T10:06:00Z"),
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewWorkflowRunsPoll(newTestGitHubClient(t, server), "o", "r", "src", "workflow_run_changed")

	events, next, err := pollFn(context.Background(), store.Cursor{})
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2", len(events))
	}
	// OccurredAt reflects updated_at, not created_at.
	if !events[0].OccurredAt.Equal(mustParseTime(t, "2026-07-19T10:01:00Z")) {
		t.Errorf("events[0].OccurredAt = %v, want the run's updated_at", events[0].OccurredAt)
	}

	wantCursor := encodeCursor(mustParseTime(t, "2026-07-19T10:05:00Z"), 101)
	if next.Value != wantCursor {
		t.Errorf("next cursor = %q, want %q (tracked by created_at/id, not updated_at)", next.Value, wantCursor)
	}
}

func TestWorkflowRunsPollSendsCreatedFilterAfterFirstPoll(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/actions/runs", func(w http.ResponseWriter, r *http.Request) {
		want := ">=2026-07-19T10:00:00Z"
		if got := r.URL.Query().Get("created"); got != want {
			t.Errorf("created query param = %q, want %q", got, want)
		}
		writeWorkflowRuns(t, w, nil)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewWorkflowRunsPoll(newTestGitHubClient(t, server), "o", "r", "src", "workflow_run_changed")
	cursor := store.Cursor{Value: encodeCursor(mustParseTime(t, "2026-07-19T10:00:00Z"), 5)}

	if _, _, err := pollFn(context.Background(), cursor); err != nil {
		t.Fatalf("poll error = %v", err)
	}
}

func TestWorkflowRunsPollSkipsAlreadySeenAtCursorBoundary(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/o/r/actions/runs", func(w http.ResponseWriter, r *http.Request) {
		writeWorkflowRuns(t, w, []map[string]any{
			runJSON(5, "2026-07-19T10:00:00Z", "2026-07-19T10:00:00Z"), // already seen
			runJSON(6, "2026-07-19T10:00:00Z", "2026-07-19T10:02:00Z"), // same created_at, new id
		})
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	pollFn := NewWorkflowRunsPoll(newTestGitHubClient(t, server), "o", "r", "src", "workflow_run_changed")
	cursor := store.Cursor{Value: encodeCursor(mustParseTime(t, "2026-07-19T10:00:00Z"), 5)}

	events, _, err := pollFn(context.Background(), cursor)
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("len(events) = %d, want 1 (run #5 already processed)", len(events))
	}
}
