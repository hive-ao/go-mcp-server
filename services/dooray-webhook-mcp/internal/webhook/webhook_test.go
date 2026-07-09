// @author Seok Kyun. Choi.
// @since 2026-07-09
package webhook

import (
	"net/http/httptest"
	"testing"
)

func TestParseNormalizesValidPostCreatedEvent(t *testing.T) {
	req := httptest.NewRequest("POST", "/webhook/dooray/abc123", nil)
	body := []byte(`{"hookEventType":"postCreated","post":{"id":"1","subject":"hi","number":1}}`)

	event, err := Parse("dooray")(req, body)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if event.Source != "dooray" {
		t.Errorf("Source = %q, want %q", event.Source, "dooray")
	}
	if event.Type != "postCreated" {
		t.Errorf("Type = %q, want %q", event.Type, "postCreated")
	}
	if string(event.Payload) != string(body) {
		t.Errorf("Payload = %q, want %q", event.Payload, body)
	}
	if event.OccurredAt.IsZero() {
		t.Error("OccurredAt was not set")
	}
}

func TestParseRejectsMalformedPayload(t *testing.T) {
	req := httptest.NewRequest("POST", "/webhook/dooray/abc123", nil)
	if _, err := Parse("dooray")(req, []byte(`not json`)); err == nil {
		t.Error("Parse() error = nil, want error for malformed JSON")
	}
}

func TestParseRejectsUnsupportedEventType(t *testing.T) {
	req := httptest.NewRequest("POST", "/webhook/dooray/abc123", nil)
	body := []byte(`{"hookEventType":"postMoved"}`)
	if _, err := Parse("dooray")(req, body); err == nil {
		t.Error("Parse() error = nil, want error for an event type ParseWebhook doesn't decode")
	}
}
