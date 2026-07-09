// @author Seok Kyun. Choi.
// @since 2026-07-09
package store

import (
	"context"
	"encoding/json"
	"time"
)

// Event is a normalized record of something that happened in an external
// system, regardless of whether it arrived via webhook or polling.
type Event struct {
	ID         int64           `json:"id"`
	Source     string          `json:"source"`
	Type       string          `json:"type"`
	Payload    json.RawMessage `json:"payload"`
	OccurredAt time.Time       `json:"occurred_at"`
	ReceivedAt time.Time       `json:"received_at"`
}

// Cursor is the last-seen position of a polling job, scoped by source and a
// caller-defined key (e.g. a table name), so one service can track more than
// one poll job.
type Cursor struct {
	Source string `json:"source"`
	Key    string `json:"key"`
	Value  string `json:"value"`
}

// Store persists events and polling cursors. Implementations must be safe
// for concurrent use.
type Store interface {
	// Append assigns e a monotonically increasing ID (and ReceivedAt if
	// unset) and persists it, returning the stored event.
	Append(ctx context.Context, e Event) (Event, error)

	// List returns up to limit events with ID > since, ordered by ID.
	List(ctx context.Context, since int64, limit int) ([]Event, error)

	// GetCursor returns the cursor for source/key. found is false if no
	// cursor has been set yet.
	GetCursor(ctx context.Context, source, key string) (cursor Cursor, found bool, err error)

	// SetCursor persists c, replacing any existing cursor for the same
	// source/key.
	SetCursor(ctx context.Context, c Cursor) error

	// Close releases the underlying storage handle.
	Close() error
}
