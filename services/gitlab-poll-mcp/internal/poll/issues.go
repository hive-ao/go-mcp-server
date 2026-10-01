// @author Seok Kyun. Choi.
// @since 2026-07-19
package poll

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	sdkgitlab "github.com/hive-ao/go-integrations-sdk/pkg/gitlab"
	"github.com/xanzy/go-gitlab"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/scheduler"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

// NewIssuesPoll returns a scheduler.PollFunc that polls projectPath's
// issues for changes since cursor, using GitLab's server-side
// `updated_after` filter (sdkgitlab.ListIssuesInput.UpdatedAfter) so each
// tick after the first only fetches what actually changed.
func NewIssuesPoll(client *gitlab.Client, projectPath, source, eventType string) scheduler.PollFunc {
	return func(ctx context.Context, cursor store.Cursor) ([]store.Event, store.Cursor, error) {
		since, lastIID := decodeCursor(cursor.Value)

		var updatedAfter *time.Time
		if !since.IsZero() {
			t := since
			updatedAfter = &t
		}

		var events []store.Event
		newSince, newIID := since, lastIID

		for page := 1; ; {
			issues, resp, err := sdkgitlab.ListIssues(client, sdkgitlab.ListIssuesInput{
				ProjectPath: projectPath, State: "all",
				OrderBy: "updated_at", Sort: "asc", UpdatedAfter: updatedAfter,
				Page: page, PerPage: 100,
			})
			if err != nil {
				return nil, cursor, fmt.Errorf("%s: 이슈 폴링 실패: %w", source, err)
			}

			for _, iss := range issues {
				updated := issueUpdatedAt(iss)
				if updated.Equal(since) && iss.IID <= lastIID {
					continue // 이전 tick에서 이미 처리한 항목 (updated_after는 경계값을 포함)
				}

				payload, err := json.Marshal(iss)
				if err != nil {
					return nil, cursor, fmt.Errorf("%s: 이슈 !%d 직렬화 실패: %w", source, iss.IID, err)
				}
				events = append(events, store.Event{
					Source: source, Type: eventType, Payload: payload, OccurredAt: updated,
				})
				newSince, newIID = updated, iss.IID
			}

			if resp.NextPage == 0 {
				break
			}
			page = resp.NextPage
		}

		return events, store.Cursor{Value: encodeCursor(newSince, newIID)}, nil
	}
}

func issueUpdatedAt(iss *gitlab.Issue) time.Time {
	if iss.UpdatedAt == nil {
		return time.Time{}
	}
	return *iss.UpdatedAt
}
