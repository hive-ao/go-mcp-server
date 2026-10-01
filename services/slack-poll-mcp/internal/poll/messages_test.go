// @author Seok Kyun. Choi.
// @since 2026-08-23
package poll

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	sdkslack "github.com/hive-ao/go-integrations-sdk/pkg/slack"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

// fakeClient is a messagesClient that returns a canned response (or error)
// regardless of the oldest argument, and records the last oldest it was
// called with so tests can assert cursor propagation.
type fakeClient struct {
	messages   []sdkslack.Message
	err        error
	lastOldest string
}

func (f *fakeClient) ListMessagesSince(_, oldest string) ([]sdkslack.Message, error) {
	f.lastOldest = oldest
	if f.err != nil {
		return nil, f.err
	}
	return f.messages, nil
}

func TestMessagesPollReturnsEventsAndAdvancesCursor(t *testing.T) {
	client := &fakeClient{messages: []sdkslack.Message{
		{Timestamp: "1700000000.000001", Text: "first"},
		{Timestamp: "1700000001.000002", Text: "second"},
	}}
	pollFn := NewMessagesPoll(client, "C1", "C1", "message_received")

	events, next, err := pollFn(context.Background(), store.Cursor{})
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2", len(events))
	}
	if events[0].Source != "C1" || events[0].Type != "message_received" {
		t.Errorf("events[0] = %+v, want Source=C1 Type=message_received", events[0])
	}
	var decoded sdkslack.Message
	if err := json.Unmarshal(events[0].Payload, &decoded); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if decoded.Text != "first" {
		t.Errorf("payload.Text = %q, want %q", decoded.Text, "first")
	}
	if next.Value != "1700000001.000002" {
		t.Errorf("next cursor = %q, want last message's timestamp", next.Value)
	}
}

func TestMessagesPollPassesCursorAsOldest(t *testing.T) {
	client := &fakeClient{}
	pollFn := NewMessagesPoll(client, "C1", "C1", "message_received")

	if _, _, err := pollFn(context.Background(), store.Cursor{Value: "1700000000.000001"}); err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if client.lastOldest != "1700000000.000001" {
		t.Errorf("ListMessagesSince called with oldest = %q, want cursor value", client.lastOldest)
	}
}

func TestMessagesPollNoNewMessagesKeepsCursor(t *testing.T) {
	client := &fakeClient{}
	pollFn := NewMessagesPoll(client, "C1", "C1", "message_received")

	cursor := store.Cursor{Value: "1700000000.000001"}
	events, next, err := pollFn(context.Background(), cursor)
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("len(events) = %d, want 0", len(events))
	}
	if next.Value != cursor.Value {
		t.Errorf("next cursor = %q, want unchanged %q", next.Value, cursor.Value)
	}
}

func TestMessagesPollPropagatesClientError(t *testing.T) {
	client := &fakeClient{err: errors.New("boom")}
	pollFn := NewMessagesPoll(client, "C1", "C1", "message_received")

	if _, _, err := pollFn(context.Background(), store.Cursor{}); err == nil {
		t.Error("poll error = nil, want error")
	}
}

func TestMessagesPollRejectsBadTimestamp(t *testing.T) {
	client := &fakeClient{messages: []sdkslack.Message{{Timestamp: "not-a-timestamp"}}}
	pollFn := NewMessagesPoll(client, "C1", "C1", "message_received")

	if _, _, err := pollFn(context.Background(), store.Cursor{}); err == nil {
		t.Error("poll error = nil, want error for an unparseable timestamp")
	}
}

func TestParseSlackTimestamp(t *testing.T) {
	got, err := parseSlackTimestamp("1700000000.123456")
	if err != nil {
		t.Fatalf("parseSlackTimestamp() error = %v", err)
	}
	if got.Unix() != 1700000000 {
		t.Errorf("Unix() = %d, want 1700000000", got.Unix())
	}
	if got.Nanosecond() != 123456000 {
		t.Errorf("Nanosecond() = %d, want 123456000", got.Nanosecond())
	}
}
