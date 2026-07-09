// @author Seok Kyun. Choi.
// @since 2026-07-09
package webhook

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xanzy/go-gitlab"
)

func TestVerifySecretAcceptsMatchingToken(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/webhook", nil)
	req.Header.Set("X-Gitlab-Token", "s3cr3t")

	if err := VerifySecret("s3cr3t")(req); err != nil {
		t.Errorf("VerifySecret() error = %v, want nil for a matching token", err)
	}
}

func TestVerifySecretRejectsWrongOrMissingToken(t *testing.T) {
	verify := VerifySecret("s3cr3t")

	wrong := httptest.NewRequest(http.MethodPost, "/webhook", nil)
	wrong.Header.Set("X-Gitlab-Token", "nope")
	if err := verify(wrong); err == nil {
		t.Error("VerifySecret() error = nil, want error for a wrong token")
	}

	missing := httptest.NewRequest(http.MethodPost, "/webhook", nil)
	if err := verify(missing); err == nil {
		t.Error("VerifySecret() error = nil, want error for a missing token")
	}
}

func TestParseNormalizesValidPushEvent(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/webhook", nil)
	req.Header.Set("X-Gitlab-Event", string(gitlab.EventTypePush))

	body := []byte(`{"object_kind":"push","ref":"refs/heads/main"}`)
	event, err := Parse("gitlab")(req, body)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if event.Source != "gitlab" {
		t.Errorf("Source = %q, want %q", event.Source, "gitlab")
	}
	if event.Type != string(gitlab.EventTypePush) {
		t.Errorf("Type = %q, want %q", event.Type, gitlab.EventTypePush)
	}
	if string(event.Payload) != string(body) {
		t.Errorf("Payload = %q, want %q", event.Payload, body)
	}
	if event.OccurredAt.IsZero() {
		t.Error("OccurredAt was not set")
	}
}

func TestParseRejectsMissingEventTypeHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/webhook", nil)
	if _, err := Parse("gitlab")(req, []byte(`{}`)); err == nil {
		t.Error("Parse() error = nil, want error when X-Gitlab-Event is missing")
	}
}

func TestParseRejectsMalformedPayload(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/webhook", nil)
	req.Header.Set("X-Gitlab-Event", string(gitlab.EventTypePush))

	if _, err := Parse("gitlab")(req, []byte(`not json`)); err == nil {
		t.Error("Parse() error = nil, want error for malformed JSON")
	}
}

func TestParseRejectsUnknownEventType(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/webhook", nil)
	req.Header.Set("X-Gitlab-Event", "Bogus Hook")

	if _, err := Parse("gitlab")(req, []byte(`{}`)); err == nil {
		t.Error("Parse() error = nil, want error for an unrecognized event type")
	}
}
