// @author Seok Kyun. Choi.
// @since 2026-07-09
package webhookhttp

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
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

func echoParse(_ *http.Request, body []byte) (store.Event, error) {
	return store.Event{Source: "gitlab", Type: "push", Payload: body}, nil
}

func TestHandlerRejectsNonPOST(t *testing.T) {
	st := newTestStore(t)
	h := Handler(st, notify.New(), nil, echoParse)

	req := httptest.NewRequest(http.MethodGet, "/webhook", nil)
	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestHandlerRejectsFailedVerify(t *testing.T) {
	st := newTestStore(t)
	verify := func(*http.Request) error { return errors.New("bad token") }
	h := Handler(st, notify.New(), verify, echoParse)

	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	if events, err := st.List(req.Context(), 0, 10); err != nil {
		t.Fatalf("List() error = %v", err)
	} else if len(events) != 0 {
		t.Error("event was stored despite failed verification")
	}
}

func TestHandlerRejectsParseError(t *testing.T) {
	st := newTestStore(t)
	parse := func(*http.Request, []byte) (store.Event, error) {
		return store.Event{}, errors.New("bad payload")
	}
	h := Handler(st, notify.New(), nil, parse)

	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`not json`))
	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestHandlerStoresEventAndBroadcasts(t *testing.T) {
	st := newTestStore(t)
	n := notify.New()
	ch, cancel := n.Subscribe()
	defer cancel()

	h := Handler(st, n, nil, echoParse)

	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{"ref":"main"}`))
	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}

	events, err := st.List(req.Context(), 0, 10)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(events) != 1 || events[0].Source != "gitlab" {
		t.Fatalf("events = %+v, want one gitlab event", events)
	}

	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("Notifier was not broadcast after a stored event")
	}
}
