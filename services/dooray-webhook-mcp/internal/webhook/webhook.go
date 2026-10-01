// @author Seok Kyun. Choi.
// @since 2026-07-09

// Package webhook adapts Dooray's project webhook delivery to
// pkg/eventmcp/webhookhttp's ParseFunc shape. Payload parsing relies
// entirely on go-integrations-sdk/pkg/dooray's ParseWebhook — this package
// adds no Dooray-specific types of its own.
//
// Unlike GitLab, Dooray's webhook registration has no secret/signature
// field (see docs/event-mcp-design.md), so there is no VerifyFunc here —
// authentication is the unguessable URL path segment configured in
// cmd/main.go, enforced by the HTTP mux route match itself.
package webhook

import (
	"fmt"
	"net/http"
	"time"

	"github.com/hive-ao/go-integrations-sdk/pkg/dooray"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

// Parse returns a ParseFunc that normalizes an incoming Dooray project
// webhook delivery into a store.Event, tagged with source and the Dooray
// hook event type (e.g. "postCreated").
func Parse(source string) func(r *http.Request, body []byte) (store.Event, error) {
	return func(_ *http.Request, body []byte) (store.Event, error) {
		eventType, _, err := dooray.ParseWebhook(body)
		if err != nil {
			return store.Event{}, fmt.Errorf("웹훅 페이로드를 파싱할 수 없습니다: %w", err)
		}

		return store.Event{
			Source:     source,
			Type:       string(eventType),
			Payload:    body,
			OccurredAt: time.Now().UTC(),
		}, nil
	}
}
