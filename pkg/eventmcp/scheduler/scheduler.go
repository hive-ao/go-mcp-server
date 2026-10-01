// @author Seok Kyun. Choi.
// @since 2026-07-09

// Package scheduler triggers a source-specific PollFunc on a fixed interval
// and persists whatever it returns. It knows nothing about any particular
// external system — that logic lives entirely in the PollFunc
// passed in by the caller, so adding a new polling target never requires
// changing this package.
package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/notify"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

// PollFunc fetches events that occurred since cursor and returns them along
// with the cursor to resume from next time. An empty events slice with an
// unchanged cursor means "nothing new".
type PollFunc func(ctx context.Context, cursor store.Cursor) (events []store.Event, next store.Cursor, err error)

// Run calls poll every interval, appending any returned events to st and
// persisting the returned cursor under source/cursorKey. It broadcasts on n
// whenever at least one event was appended, waking any wait_for_event
// callers. Run blocks until ctx is cancelled.
func Run(ctx context.Context, interval time.Duration, source, cursorKey string, poll PollFunc, st store.Store, n *notify.Notifier, logger *log.Logger) error {
	tick := func() {
		cursor, _, err := st.GetCursor(ctx, source, cursorKey)
		if err != nil {
			logger.Printf("%s: 커서 조회 실패: %v", source, err)
			return
		}
		cursor.Source, cursor.Key = source, cursorKey

		events, next, err := poll(ctx, cursor)
		if err != nil {
			logger.Printf("%s: 폴링 실패: %v", source, err)
			return
		}

		for _, e := range events {
			if _, err := st.Append(ctx, e); err != nil {
				logger.Printf("%s: 이벤트 저장 실패: %v", source, err)
				return
			}
		}

		if len(events) == 0 {
			return
		}

		next.Source, next.Key = source, cursorKey
		if err := st.SetCursor(ctx, next); err != nil {
			logger.Printf("%s: 커서 저장 실패: %v", source, err)
			return
		}
		n.Broadcast()
	}

	tick()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			tick()
		}
	}
}
