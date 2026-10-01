// @author Seok Kyun. Choi.
// @since 2026-08-23

// Package poll implements slack-poll-mcp's scheduler.PollFunc for channel
// messages, via go-integrations-sdk/pkg/slack rather than calling the Slack
// API directly (see CLAUDE.local.md).
package poll

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	sdkslack "github.com/hive-ao/go-integrations-sdk/pkg/slack"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/scheduler"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

// messagesClient is the subset of *sdkslack.Client this poller needs.
// Defined locally (rather than depending on *sdkslack.Client directly)
// because pkg/slack deliberately doesn't expose a way to point its
// underlying slack-go client at a different API URL (it hides slack-go's
// client type — see go-integrations-sdk's docs/design.md), so tests
// substitute a fake implementation instead of an httptest server.
type messagesClient interface {
	ListMessagesSince(channelID, oldest string) ([]sdkslack.Message, error)
}

// NewMessagesPoll returns a scheduler.PollFunc that polls channelID's
// top-level messages for changes since cursor, using Slack's server-side
// Oldest filter (sdkslack.ListMessagesSince) so each tick after the first
// only fetches what's new. Thread replies are not polled — see
// docs/work-slack-poll-mcp-20260823.md.
func NewMessagesPoll(client messagesClient, channelID, source, eventType string) scheduler.PollFunc {
	return func(_ context.Context, cursor store.Cursor) ([]store.Event, store.Cursor, error) {
		messages, err := client.ListMessagesSince(channelID, cursor.Value)
		if err != nil {
			return nil, cursor, fmt.Errorf("%s: 메시지 폴링 실패: %w", source, err)
		}
		if len(messages) == 0 {
			return nil, cursor, nil
		}

		events := make([]store.Event, 0, len(messages))
		for _, m := range messages {
			occurredAt, err := parseSlackTimestamp(m.Timestamp)
			if err != nil {
				return nil, cursor, fmt.Errorf("%s: 메시지 %s 시각 파싱 실패: %w", source, m.Timestamp, err)
			}
			payload, err := json.Marshal(m)
			if err != nil {
				return nil, cursor, fmt.Errorf("%s: 메시지 %s 직렬화 실패: %w", source, m.Timestamp, err)
			}
			events = append(events, store.Event{
				Source: source, Type: eventType, Payload: payload, OccurredAt: occurredAt,
			})
		}

		next := store.Cursor{Value: messages[len(messages)-1].Timestamp}
		return events, next, nil
	}
}

// parseSlackTimestamp converts a Slack message ts ("<seconds>.<fraction>",
// e.g. "1787467407.756859") into a time.Time. The fraction is padded or
// truncated to 9 digits (nanoseconds) since Slack always sends 6
// (microseconds).
func parseSlackTimestamp(ts string) (time.Time, error) {
	sec, frac, _ := strings.Cut(ts, ".")
	seconds, err := strconv.ParseInt(sec, 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("올바르지 않은 timestamp: %q", ts)
	}

	var nsec int64
	if frac != "" {
		frac = (frac + "000000000")[:9]
		nsec, err = strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return time.Time{}, fmt.Errorf("올바르지 않은 timestamp: %q", ts)
		}
	}
	return time.Unix(seconds, nsec).UTC(), nil
}
