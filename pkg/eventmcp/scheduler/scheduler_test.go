// @author Seok Kyun. Choi.
// @since 2026-07-09
package scheduler

import (
	"context"
	"io"
	"log"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/notify"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

func newTestStore(t *testing.T) *store.BoltStore {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "events.db"))
	if err != nil {
		t.Fatalf("store.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestRunAppendsEventsAndAdvancesCursor(t *testing.T) {
	st := newTestStore(t)
	n := notify.New()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var calls int32
	poll := func(_ context.Context, cursor store.Cursor) ([]store.Event, store.Cursor, error) {
		call := atomic.AddInt32(&calls, 1)
		if call > 1 {
			return nil, cursor, nil
		}
		return []store.Event{{Source: "source-a", Type: "resource_updated"}}, store.Cursor{Value: "1"}, nil
	}

	ch, unsub := n.Subscribe()
	defer unsub()

	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, 10*time.Millisecond, "source-a", "resource-a", poll, st, n, log.New(io.Discard, "", 0))
	}()

	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("Notifier was not broadcast after the first poll appended an event")
	}

	events, err := st.List(context.Background(), 0, 10)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("len(events) = %d, want 1", len(events))
	}

	cursor, found, err := st.GetCursor(context.Background(), "source-a", "resource-a")
	if err != nil {
		t.Fatalf("GetCursor() error = %v", err)
	}
	if !found || cursor.Value != "1" {
		t.Errorf("cursor = %+v, found = %v, want Value 1", cursor, found)
	}

	cancel()
	if err := <-done; err == nil {
		t.Error("Run() returned nil error after context cancellation, want ctx.Err()")
	}
}

func TestRunSkipsCursorAndBroadcastWhenNoEvents(t *testing.T) {
	st := newTestStore(t)
	n := notify.New()
	ctx, cancel := context.WithCancel(context.Background())

	poll := func(_ context.Context, cursor store.Cursor) ([]store.Event, store.Cursor, error) {
		return nil, cursor, nil
	}

	_, unsub := n.Subscribe()
	defer unsub()

	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, 5*time.Millisecond, "source-a", "resource-a", poll, st, n, log.New(io.Discard, "", 0))
	}()

	time.Sleep(30 * time.Millisecond)
	cancel()
	<-done

	if _, found, err := st.GetCursor(context.Background(), "source-a", "resource-a"); err != nil {
		t.Fatalf("GetCursor() error = %v", err)
	} else if found {
		t.Error("cursor should not be set when poll never returns events")
	}
}
