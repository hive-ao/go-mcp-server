// @author Seok Kyun. Choi.
// @since 2026-07-09

// Package notify provides an in-process fan-out broadcaster used to wake up
// blocking "wait_for_event" tool calls as soon as a webhook receiver or
// polling job appends a new event to the store. It exists only because the
// ingester (webhook/scheduler) and the MCP tool handler run in the same
// process — there is no need for SSE or an external message queue.
package notify

import "sync"

// Notifier broadcasts a signal to every currently subscribed waiter. It
// carries no payload; subscribers re-read the store after waking up.
type Notifier struct {
	mu   sync.Mutex
	subs map[chan struct{}]struct{}
}

// New returns a ready-to-use Notifier.
func New() *Notifier {
	return &Notifier{subs: make(map[chan struct{}]struct{})}
}

// Subscribe registers a new waiter and returns a channel that is closed on
// the next Broadcast, plus a cancel func that must be called once the
// waiter is done (whether or not it woke up) to avoid leaking the channel.
func (n *Notifier) Subscribe() (ch <-chan struct{}, cancel func()) {
	c := make(chan struct{})
	n.mu.Lock()
	n.subs[c] = struct{}{}
	n.mu.Unlock()

	return c, func() {
		n.mu.Lock()
		defer n.mu.Unlock()
		if _, ok := n.subs[c]; ok {
			delete(n.subs, c)
			close(c)
		}
	}
}

// Broadcast wakes every currently subscribed waiter exactly once. Waiters
// that subscribe after Broadcast returns are not affected.
func (n *Notifier) Broadcast() {
	n.mu.Lock()
	defer n.mu.Unlock()
	for c := range n.subs {
		close(c)
	}
	n.subs = make(map[chan struct{}]struct{})
}
