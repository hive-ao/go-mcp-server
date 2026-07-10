// @author Seok Kyun. Choi.
// @since 2026-07-09
package scheduler

import (
	"context"
	"errors"
	"io"
	"log"
	"sync"
	"time"

	"github.com/syakuis/pkg/eventmcp/notify"
	"github.com/syakuis/pkg/eventmcp/store"
)

// Target describes one poll job for Manager to run: an identifier (used as
// both the event Source and the cursor key), how often to run Poll, and an
// opaque Fingerprint the caller computes from whatever it considers this
// target's "content" (DSN, query text, interval, ...). Manager only
// restarts a running target when Fingerprint changes — it never inspects
// Poll itself, since func values aren't comparable.
//
// Closer, if non-nil, is closed by Manager exactly once: either when this
// target is superseded by a new Target with the same ID but a different
// Fingerprint (after the old goroutine is stopped), or when the caller's
// freshly built Target turns out to be unchanged and is therefore never
// started (the already-running one keeps going, so the redundant one just
// built — e.g. a newly opened *sql.DB — needs closing instead of leaking).
type Target struct {
	ID          string
	Interval    time.Duration
	Fingerprint string
	Poll        PollFunc
	Closer      io.Closer
}

type runningTarget struct {
	fingerprint string
	cancel      context.CancelFunc
	closer      io.Closer
}

// Manager runs a dynamic set of Targets concurrently, each as its own Run
// goroutine, and reconciles that set against a caller-supplied list on
// demand — e.g. after re-reading a config file. This is what lets a
// service support multiple poll targets (potentially against different
// hosts) that can be added, removed, or changed without a process restart,
// without Manager knowing anything about what a "target" represents
// (MariaDB, or anything else a future PollFunc might poll).
type Manager struct {
	parentCtx context.Context
	st        store.Store
	n         *notify.Notifier
	logger    *log.Logger

	mu      sync.Mutex
	running map[string]runningTarget
}

// NewManager returns a Manager whose target goroutines run under parentCtx
// — that context must span the process lifetime (not any single request
// or tool call), since a target's Poll loop must keep running independent
// of whatever triggered Reconcile.
func NewManager(parentCtx context.Context, st store.Store, n *notify.Notifier, logger *log.Logger) *Manager {
	return &Manager{parentCtx: parentCtx, st: st, n: n, logger: logger, running: make(map[string]runningTarget)}
}

// Reconcile starts targets that are new or whose Fingerprint changed since
// the last Reconcile, stops targets no longer present, and leaves
// unchanged targets running untouched (closing the redundant Closer on the
// incoming Target for those, since it was never used).
func (m *Manager) Reconcile(targets []Target) {
	m.mu.Lock()
	defer m.mu.Unlock()

	want := make(map[string]Target, len(targets))
	for _, t := range targets {
		want[t.ID] = t
	}

	for id, r := range m.running {
		if t, ok := want[id]; ok && t.Fingerprint == r.fingerprint {
			continue
		}
		r.cancel()
		if r.closer != nil {
			_ = r.closer.Close()
		}
		delete(m.running, id)
	}

	for id, t := range want {
		if r, ok := m.running[id]; ok && r.fingerprint == t.Fingerprint {
			if t.Closer != nil {
				_ = t.Closer.Close()
			}
			continue
		}

		ctx, cancel := context.WithCancel(m.parentCtx)
		go func(t Target) {
			if err := Run(ctx, t.Interval, t.ID, "default", t.Poll, m.st, m.n, m.logger); err != nil && !errors.Is(err, context.Canceled) {
				m.logger.Printf("%s: scheduler 종료: %v", t.ID, err)
			}
		}(t)
		m.running[id] = runningTarget{fingerprint: t.Fingerprint, cancel: cancel, closer: t.Closer}
	}
}

// IDs returns the currently running target IDs, in no particular order.
func (m *Manager) IDs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()

	ids := make([]string, 0, len(m.running))
	for id := range m.running {
		ids = append(ids, id)
	}
	return ids
}

// StopAll cancels every running target and closes its Closer, if any.
func (m *Manager) StopAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for id, r := range m.running {
		r.cancel()
		if r.closer != nil {
			_ = r.closer.Close()
		}
		delete(m.running, id)
	}
}
