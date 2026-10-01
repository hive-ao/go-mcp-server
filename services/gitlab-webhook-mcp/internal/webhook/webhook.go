// @author Seok Kyun. Choi.
// @since 2026-07-09

// Package webhook adapts GitLab's project webhook delivery to
// pkg/eventmcp/webhookhttp's VerifyFunc/ParseFunc shape. Header reading
// (event type, token) uses xanzy/go-gitlab directly — those are trivial
// http.Header lookups, not payload parsing. The payload itself is parsed via
// go-integrations-sdk/pkg/gitlab.ParseHook (a thin pass-through to xanzy's
// own ParseHook) so that turning untrusted webhook bytes into typed events
// happens through the SDK rather than directly in this service (see
// docs/event-mcp-design.md). This package adds no GitLab-specific types of
// its own.
package webhook

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"time"

	sdkgitlab "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
	"github.com/xanzy/go-gitlab"
)

// VerifySecret returns a VerifyFunc that compares the request's
// X-Gitlab-Token header against secret using a constant-time comparison.
func VerifySecret(secret string) func(r *http.Request) error {
	return func(r *http.Request) error {
		token := gitlab.HookEventToken(r)
		if subtle.ConstantTimeCompare([]byte(token), []byte(secret)) != 1 {
			return errors.New("X-Gitlab-Token이 올바르지 않습니다")
		}
		return nil
	}
}

// Parse returns a ParseFunc that validates the request's X-Gitlab-Event
// header and body via go-integrations-sdk/pkg/gitlab's ParseHook, then
// normalizes it into a store.Event tagged with source and the GitLab event
// type. The raw body is kept as Payload — callers that need the typed event
// can decode it themselves via xanzy/go-gitlab's event types.
func Parse(source string) func(r *http.Request, body []byte) (store.Event, error) {
	return func(r *http.Request, body []byte) (store.Event, error) {
		eventType := gitlab.HookEventType(r)
		if eventType == "" {
			return store.Event{}, errors.New("X-Gitlab-Event 헤더가 없습니다")
		}
		if _, err := sdkgitlab.ParseHook(eventType, body); err != nil {
			return store.Event{}, fmt.Errorf("웹훅 페이로드를 파싱할 수 없습니다: %w", err)
		}

		now := time.Now().UTC()
		return store.Event{
			Source:     source,
			Type:       string(eventType),
			Payload:    body,
			OccurredAt: now,
		}, nil
	}
}
