// @author Seok Kyun. Choi.
// @since 2026-07-09
package store

import (
	"context"
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *BoltStore {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "events.db"))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestAppendAssignsIncrementingIDs(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	first, err := s.Append(ctx, Event{Source: "gitlab", Type: "push"})
	if err != nil {
		t.Fatalf("Append() error = %v", err)
	}
	second, err := s.Append(ctx, Event{Source: "gitlab", Type: "push"})
	if err != nil {
		t.Fatalf("Append() error = %v", err)
	}

	if first.ID != 1 || second.ID != 2 {
		t.Errorf("ID = %d, %d, want 1, 2", first.ID, second.ID)
	}
	if second.ReceivedAt.IsZero() {
		t.Error("ReceivedAt was not set")
	}
}

func TestListReturnsEventsSinceID(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	for range 5 {
		if _, err := s.Append(ctx, Event{Source: "gitlab", Type: "push"}); err != nil {
			t.Fatalf("Append() error = %v", err)
		}
	}

	events, err := s.List(ctx, 2, 10)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("len(events) = %d, want 3", len(events))
	}
	if events[0].ID != 3 {
		t.Errorf("events[0].ID = %d, want 3", events[0].ID)
	}
}

func TestListRespectsLimit(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	for range 5 {
		if _, err := s.Append(ctx, Event{Source: "gitlab", Type: "push"}); err != nil {
			t.Fatalf("Append() error = %v", err)
		}
	}

	events, err := s.List(ctx, 0, 2)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2", len(events))
	}
}

func TestCursorRoundTrip(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	if _, found, err := s.GetCursor(ctx, "source-a", "resource-a"); err != nil {
		t.Fatalf("GetCursor() error = %v", err)
	} else if found {
		t.Error("found = true for a cursor that was never set")
	}

	want := Cursor{Source: "source-a", Key: "resource-a", Value: "cursor-42"}
	if err := s.SetCursor(ctx, want); err != nil {
		t.Fatalf("SetCursor() error = %v", err)
	}

	got, found, err := s.GetCursor(ctx, "source-a", "resource-a")
	if err != nil {
		t.Fatalf("GetCursor() error = %v", err)
	}
	if !found {
		t.Fatal("found = false after SetCursor")
	}
	if got != want {
		t.Errorf("GetCursor() = %+v, want %+v", got, want)
	}
}

func TestCursorScopedBySourceAndKey(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	if err := s.SetCursor(ctx, Cursor{Source: "source-a", Key: "resource-a", Value: "a"}); err != nil {
		t.Fatalf("SetCursor() error = %v", err)
	}
	if err := s.SetCursor(ctx, Cursor{Source: "source-a", Key: "resource-b", Value: "b"}); err != nil {
		t.Fatalf("SetCursor() error = %v", err)
	}

	resourceA, _, err := s.GetCursor(ctx, "source-a", "resource-a")
	if err != nil {
		t.Fatalf("GetCursor() error = %v", err)
	}
	if resourceA.Value != "a" {
		t.Errorf("resourceA.Value = %q, want %q", resourceA.Value, "a")
	}

	resourceB, _, err := s.GetCursor(ctx, "source-a", "resource-b")
	if err != nil {
		t.Fatalf("GetCursor() error = %v", err)
	}
	if resourceB.Value != "b" {
		t.Errorf("resourceB.Value = %q, want %q", resourceB.Value, "b")
	}
}
