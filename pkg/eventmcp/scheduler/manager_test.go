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

type fakeCloser struct {
	closed int32
}

func (c *fakeCloser) Close() error {
	atomic.AddInt32(&c.closed, 1)
	return nil
}

func (c *fakeCloser) isClosed() bool {
	return atomic.LoadInt32(&c.closed) > 0
}

func newManagerTestStore(t *testing.T) *store.BoltStore {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "events.db"))
	if err != nil {
		t.Fatalf("store.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func noopPoll(_ context.Context, cursor store.Cursor) ([]store.Event, store.Cursor, error) {
	return nil, cursor, nil
}

func waitForIDs(t *testing.T, m *Manager, want int) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if len(m.IDs()) == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("IDs() never reached length %d, got %v", want, m.IDs())
}

func TestManagerReconcileStartsNewTarget(t *testing.T) {
	st := newManagerTestStore(t)
	ctx := t.Context()

	m := NewManager(ctx, st, notify.New(), log.New(io.Discard, "", 0))
	m.Reconcile([]Target{{ID: "a", Interval: time.Hour, Fingerprint: "v1", Poll: noopPoll}})

	waitForIDs(t, m, 1)
	if ids := m.IDs(); ids[0] != "a" {
		t.Fatalf("IDs() = %v, want [a]", ids)
	}
}

func TestManagerReconcileLeavesUnchangedTargetRunningAndClosesRedundantCloser(t *testing.T) {
	st := newManagerTestStore(t)
	ctx := t.Context()

	m := NewManager(ctx, st, notify.New(), log.New(io.Discard, "", 0))
	first := &fakeCloser{}
	m.Reconcile([]Target{{ID: "a", Interval: time.Hour, Fingerprint: "v1", Poll: noopPoll, Closer: first}})
	waitForIDs(t, m, 1)

	redundant := &fakeCloser{}
	m.Reconcile([]Target{{ID: "a", Interval: time.Hour, Fingerprint: "v1", Poll: noopPoll, Closer: redundant}})

	if first.isClosed() {
		t.Error("the still-running target's original Closer was closed, want it left alone")
	}
	if !redundant.isClosed() {
		t.Error("the redundant (never-started) Closer was not closed, want it closed to avoid leaking it")
	}
}

func TestManagerReconcileRestartsChangedTarget(t *testing.T) {
	st := newManagerTestStore(t)
	ctx := t.Context()

	m := NewManager(ctx, st, notify.New(), log.New(io.Discard, "", 0))
	oldCloser := &fakeCloser{}
	m.Reconcile([]Target{{ID: "a", Interval: time.Hour, Fingerprint: "v1", Poll: noopPoll, Closer: oldCloser}})
	waitForIDs(t, m, 1)

	newCloser := &fakeCloser{}
	m.Reconcile([]Target{{ID: "a", Interval: time.Hour, Fingerprint: "v2", Poll: noopPoll, Closer: newCloser}})
	waitForIDs(t, m, 1)

	if !oldCloser.isClosed() {
		t.Error("the superseded target's Closer was not closed")
	}
	if newCloser.isClosed() {
		t.Error("the newly started target's Closer was closed, want it left open while running")
	}
}

func TestManagerReconcileStopsRemovedTarget(t *testing.T) {
	st := newManagerTestStore(t)
	ctx := t.Context()

	m := NewManager(ctx, st, notify.New(), log.New(io.Discard, "", 0))
	closer := &fakeCloser{}
	m.Reconcile([]Target{{ID: "a", Interval: time.Hour, Fingerprint: "v1", Poll: noopPoll, Closer: closer}})
	waitForIDs(t, m, 1)

	m.Reconcile(nil)

	if !closer.isClosed() {
		t.Error("the removed target's Closer was not closed")
	}
	if ids := m.IDs(); len(ids) != 0 {
		t.Errorf("IDs() = %v, want empty after removal", ids)
	}
}

func TestManagerStopAll(t *testing.T) {
	st := newManagerTestStore(t)
	ctx := t.Context()

	m := NewManager(ctx, st, notify.New(), log.New(io.Discard, "", 0))
	closer := &fakeCloser{}
	m.Reconcile([]Target{{ID: "a", Interval: time.Hour, Fingerprint: "v1", Poll: noopPoll, Closer: closer}})
	waitForIDs(t, m, 1)

	m.StopAll()

	if !closer.isClosed() {
		t.Error("StopAll did not close the running target's Closer")
	}
	if ids := m.IDs(); len(ids) != 0 {
		t.Errorf("IDs() = %v, want empty after StopAll", ids)
	}
}
