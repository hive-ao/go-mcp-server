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

	sdkdooray "github.com/hive-ao/go-integrations-sdk/pkg/dooray"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

func mustParseTime(t *testing.T, s string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("parse time %q: %v", s, err)
	}
	return parsed
}

func taskRawJSON(taskNumber, updatedAt, subject string) map[string]any {
	return map[string]any{
		"id":         "id-" + taskNumber,
		"taskNumber": taskNumber,
		"subject":    subject,
		"createdAt":  updatedAt,
		"updatedAt":  updatedAt,
	}
}

func writeTasksResponse(t *testing.T, w http.ResponseWriter, tasks []map[string]any, totalCount int) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	body := map[string]any{"totalCount": totalCount, "result": tasks}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Fatalf("encode response: %v", err)
	}
}

func TestTasksPollOmitsUpdatedAtFilterOnFirstPoll(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/project/v1/projects/proj/posts", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("updatedAt"); got != "" {
			t.Errorf("updatedAt query param = %q, want empty on first poll", got)
		}
		tasks := []map[string]any{
			taskRawJSON("DEV/1", "2026-07-19T10:00:00Z", "first"),
			taskRawJSON("DEV/2", "2026-07-19T10:10:00Z", "second"),
		}
		writeTasksResponse(t, w, tasks, len(tasks))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := sdkdooray.New(server.URL, "token")
	pollFn := NewTasksPoll(client, "proj", "DEV", "post_changed")

	events, next, err := pollFn(context.Background(), store.Cursor{})
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2", len(events))
	}
	if events[0].Source != "DEV" || events[0].Type != "post_changed" {
		t.Errorf("events[0] = %+v, want Source=DEV Type=post_changed", events[0])
	}

	wantCursor := encodeCursor(mustParseTime(t, "2026-07-19T10:10:00Z"), 2)
	if next.Value != wantCursor {
		t.Errorf("next cursor = %q, want %q", next.Value, wantCursor)
	}
}

func TestTasksPollSendsUpdatedAtRangeAfterFirstPoll(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/project/v1/projects/proj/posts", func(w http.ResponseWriter, r *http.Request) {
		got := r.URL.Query().Get("updatedAt")
		if got == "" {
			t.Fatal("updatedAt query param was empty, want a <cursor>~<now> range")
		}
		wantPrefix := "2026-07-19T10:00:00Z~"
		if len(got) < len(wantPrefix) || got[:len(wantPrefix)] != wantPrefix {
			t.Errorf("updatedAt = %q, want it to start with %q", got, wantPrefix)
		}
		writeTasksResponse(t, w, nil, 0)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := sdkdooray.New(server.URL, "token")
	pollFn := NewTasksPoll(client, "proj", "DEV", "post_changed")
	cursor := store.Cursor{Value: encodeCursor(mustParseTime(t, "2026-07-19T10:00:00Z"), 1)}

	if _, _, err := pollFn(context.Background(), cursor); err != nil {
		t.Fatalf("poll error = %v", err)
	}
}

func TestTasksPollPaginatesUntilTotalCountReached(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/project/v1/projects/proj/posts", func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		if page == "1" {
			writeTasksResponse(t, w, []map[string]any{taskRawJSON("DEV/2", "2026-07-19T10:05:00Z", "page2")}, 2)
			return
		}
		writeTasksResponse(t, w, []map[string]any{taskRawJSON("DEV/1", "2026-07-19T10:00:00Z", "page1")}, 2)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	origPageSize := pageSize
	pageSize = 1
	defer func() { pageSize = origPageSize }()

	client := sdkdooray.New(server.URL, "token")
	pollFn := NewTasksPoll(client, "proj", "DEV", "post_changed")

	events, _, err := pollFn(context.Background(), store.Cursor{})
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2 across both pages", len(events))
	}
}

func TestTasksPollSkipsAlreadySeenAtCursorBoundary(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/project/v1/projects/proj/posts", func(w http.ResponseWriter, r *http.Request) {
		tasks := []map[string]any{
			taskRawJSON("DEV/1", "2026-07-19T10:00:00Z", "already seen"),
			taskRawJSON("DEV/2", "2026-07-19T10:00:00Z", "new, same timestamp"),
		}
		writeTasksResponse(t, w, tasks, len(tasks))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := sdkdooray.New(server.URL, "token")
	pollFn := NewTasksPoll(client, "proj", "DEV", "post_changed")
	cursor := store.Cursor{Value: encodeCursor(mustParseTime(t, "2026-07-19T10:00:00Z"), 1)}

	events, _, err := pollFn(context.Background(), cursor)
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("len(events) = %d, want 1 (DEV/1 already processed)", len(events))
	}
}
