// @author Seok Kyun. Choi.
// @since 2026-07-19
package poll

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"

	sdkdooray "github.com/hive-ao/go-integrations-sdk/pkg/dooray"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/scheduler"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

// pageSize is a var (not const) so tests can shrink it to exercise
// pagination without generating hundreds of fake rows.
var pageSize = 100

// NewTasksPoll returns a scheduler.PollFunc that polls projectID's tasks
// (posts) for changes since cursor, using Dooray's `updatedAt` closed-range
// filter (`<cursor>~<now>`, per Dooray's documented DATE_PATTERN syntax —
// see go-integrations-sdk/docs/dooray-api) so each tick after the first
// only fetches what changed in that window.
func NewTasksPoll(client *sdkdooray.Client, projectID, source, eventType string) scheduler.PollFunc {
	return func(ctx context.Context, cursor store.Cursor) ([]store.Event, store.Cursor, error) {
		since, lastNumber := decodeCursor(cursor.Value)
		now := time.Now().UTC()

		var events []store.Event
		newSince, newNumber := since, lastNumber

		for page := 0; ; {
			params := url.Values{}
			if !since.IsZero() {
				params.Set("updatedAt", since.Format(time.RFC3339)+"~"+now.Format(time.RFC3339))
			}
			params.Set("order", "postUpdatedAt")
			params.Set("size", strconv.Itoa(pageSize))
			params.Set("page", strconv.Itoa(page))

			tasks, total, err := client.FetchTasks(projectID, params)
			if err != nil {
				return nil, cursor, fmt.Errorf("%s: 업무 폴링 실패: %w", source, err)
			}

			for _, t := range tasks {
				number := postNumberSuffix(t.PostNumber)
				if t.UpdatedAt.Equal(since) && number <= lastNumber {
					continue // 이전 tick에서 이미 처리한 항목 (updatedAt 범위는 경계값을 포함)
				}

				payload, err := json.Marshal(t)
				if err != nil {
					return nil, cursor, fmt.Errorf("%s: 업무 %s 직렬화 실패: %w", source, t.PostNumber, err)
				}
				events = append(events, store.Event{
					Source: source, Type: eventType, Payload: payload, OccurredAt: t.UpdatedAt,
				})
				if t.UpdatedAt.After(newSince) || (t.UpdatedAt.Equal(newSince) && number > newNumber) {
					newSince, newNumber = t.UpdatedAt, number
				}
			}

			if len(tasks) < pageSize || (page+1)*pageSize >= total {
				break
			}
			page++
		}

		return events, store.Cursor{Value: encodeCursor(newSince, newNumber)}, nil
	}
}
