// @author Seok Kyun. Choi.
// @since 2026-07-09

// Package webhookhttp provides a generic HTTP handler for receiving webhook
// deliveries. It knows nothing about any particular external system (GitLab,
// Dooray, ...) — verification and payload parsing are supplied by the caller
// as VerifyFunc/ParseFunc, so this package never changes when a new webhook
// source is added.
package webhookhttp

import (
	"io"
	"net/http"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/notify"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

// VerifyFunc authenticates an incoming webhook request (e.g. comparing a
// secret header, or a random token embedded in the URL path). It returns an
// error if the request should be rejected.
type VerifyFunc func(r *http.Request) error

// ParseFunc normalizes a verified webhook request's body into a store.Event.
// r is provided alongside body so a ParseFunc can also read headers (e.g.
// GitLab's X-Gitlab-Event).
type ParseFunc func(r *http.Request, body []byte) (store.Event, error)

// Handler returns an http.HandlerFunc that verifies, parses, and persists
// each incoming POST as an event, then broadcasts on n so any blocked
// wait_for_event tool calls wake up.
func Handler(st store.Store, n *notify.Notifier, verify VerifyFunc, parse ParseFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST만 허용됩니다", http.StatusMethodNotAllowed)
			return
		}

		if verify != nil {
			if err := verify(r); err != nil {
				http.Error(w, err.Error(), http.StatusUnauthorized)
				return
			}
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "요청 본문을 읽을 수 없습니다", http.StatusBadRequest)
			return
		}

		event, err := parse(r, body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if _, err := st.Append(r.Context(), event); err != nil {
			http.Error(w, "이벤트를 저장할 수 없습니다", http.StatusInternalServerError)
			return
		}

		n.Broadcast()
		w.WriteHeader(http.StatusNoContent)
	}
}
