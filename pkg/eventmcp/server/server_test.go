// @author Seok Kyun. Choi.
// @since 2026-07-09
package server

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/notify"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

func newTestSession(t *testing.T) (*mcp.ClientSession, *store.BoltStore, *notify.Notifier) {
	t.Helper()

	st, err := store.Open(filepath.Join(t.TempDir(), "events.db"))
	if err != nil {
		t.Fatalf("store.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	n := notify.New()
	srv := New("eventmcp-test", "test", st, n)

	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(ctx, t1, nil); err != nil {
		t.Fatalf("server.Connect() error = %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	session, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatalf("client.Connect() error = %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })

	return session, st, n
}

func callToolJSON(t *testing.T, ctx context.Context, session *mcp.ClientSession, name string, args map[string]any, out any) *mcp.CallToolResult {
	t.Helper()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%q) error = %v", name, err)
	}
	if result.IsError {
		t.Fatalf("CallTool(%q) IsError = true, content = %+v", name, result.Content)
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("CallTool(%q) content[0] type = %T, want *mcp.TextContent", name, result.Content[0])
	}
	if out != nil {
		if err := json.Unmarshal([]byte(text.Text), out); err != nil {
			t.Fatalf("unmarshal %q result: %v", name, err)
		}
	}
	return result
}

func TestListEventsReturnsStoredEvents(t *testing.T) {
	session, st, _ := newTestSession(t)
	ctx := context.Background()

	if _, err := st.Append(ctx, store.Event{Source: "gitlab", Type: "push"}); err != nil {
		t.Fatalf("Append() error = %v", err)
	}
	if _, err := st.Append(ctx, store.Event{Source: "gitlab", Type: "push"}); err != nil {
		t.Fatalf("Append() error = %v", err)
	}

	var out ListEventsOutput
	callToolJSON(t, ctx, session, "list_events", nil, &out)
	if len(out.Events) != 2 {
		t.Fatalf("len(Events) = %d, want 2", len(out.Events))
	}
}

func TestListEventsSinceFiltersOlderEvents(t *testing.T) {
	session, st, _ := newTestSession(t)
	ctx := context.Background()

	for range 3 {
		if _, err := st.Append(ctx, store.Event{Source: "gitlab", Type: "push"}); err != nil {
			t.Fatalf("Append() error = %v", err)
		}
	}

	var out ListEventsOutput
	callToolJSON(t, ctx, session, "list_events", map[string]any{"since": 1}, &out)
	if len(out.Events) != 2 {
		t.Fatalf("len(Events) = %d, want 2", len(out.Events))
	}
	if out.Events[0].ID != 2 {
		t.Errorf("Events[0].ID = %d, want 2", out.Events[0].ID)
	}
}

func TestGetStatusReflectsLastEvent(t *testing.T) {
	session, st, _ := newTestSession(t)
	ctx := context.Background()

	var empty GetStatusOutput
	callToolJSON(t, ctx, session, "get_status", nil, &empty)
	if empty.LastEventID != 0 {
		t.Errorf("LastEventID = %d, want 0 before any event", empty.LastEventID)
	}

	if _, err := st.Append(ctx, store.Event{Source: "gitlab", Type: "push"}); err != nil {
		t.Fatalf("Append() error = %v", err)
	}

	var out GetStatusOutput
	callToolJSON(t, ctx, session, "get_status", nil, &out)
	if out.LastEventID != 1 {
		t.Errorf("LastEventID = %d, want 1", out.LastEventID)
	}
	if out.LastEventTime == nil {
		t.Error("LastEventTime = nil, want non-nil after an event was appended")
	}
}

func TestWaitForEventReturnsImmediatelyWhenEventsAlreadyExist(t *testing.T) {
	session, st, _ := newTestSession(t)
	ctx := context.Background()

	if _, err := st.Append(ctx, store.Event{Source: "gitlab", Type: "push"}); err != nil {
		t.Fatalf("Append() error = %v", err)
	}

	var out WaitForEventOutput
	callToolJSON(t, ctx, session, "wait_for_event", map[string]any{"since_id": 0}, &out)
	if out.TimedOut {
		t.Error("TimedOut = true, want false when an event already satisfies since_id")
	}
	if len(out.Events) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(out.Events))
	}
}

func TestWaitForEventWakesOnNewEvent(t *testing.T) {
	session, st, n := newTestSession(t)
	ctx := context.Background()

	type result struct {
		out WaitForEventOutput
		err error
	}
	done := make(chan result, 1)
	go func() {
		res, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "wait_for_event",
			Arguments: map[string]any{"since_id": 0, "timeout_seconds": 5},
		})
		if err != nil {
			done <- result{err: err}
			return
		}
		var out WaitForEventOutput
		text := res.Content[0].(*mcp.TextContent)
		_ = json.Unmarshal([]byte(text.Text), &out)
		done <- result{out: out}
	}()

	time.Sleep(50 * time.Millisecond) // give wait_for_event time to subscribe
	if _, err := st.Append(ctx, store.Event{Source: "gitlab", Type: "push"}); err != nil {
		t.Fatalf("Append() error = %v", err)
	}
	n.Broadcast()

	select {
	case r := <-done:
		if r.err != nil {
			t.Fatalf("CallTool() error = %v", r.err)
		}
		if r.out.TimedOut {
			t.Error("TimedOut = true, want false after Broadcast")
		}
		if len(r.out.Events) != 1 {
			t.Fatalf("len(Events) = %d, want 1", len(r.out.Events))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("wait_for_event did not return after Broadcast")
	}
}

func TestWaitForEventTimesOut(t *testing.T) {
	session, _, _ := newTestSession(t)
	ctx := context.Background()

	var out WaitForEventOutput
	callToolJSON(t, ctx, session, "wait_for_event", map[string]any{"timeout_seconds": 1}, &out)
	if !out.TimedOut {
		t.Error("TimedOut = false, want true when no event arrives before the timeout")
	}
	if len(out.Events) != 0 {
		t.Errorf("len(Events) = %d, want 0 on timeout", len(out.Events))
	}
}
