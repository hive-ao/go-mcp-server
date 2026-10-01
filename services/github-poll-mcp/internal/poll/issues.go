// @author Seok Kyun. Choi.
// @since 2026-07-19
package poll

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/go-github/v69/github"
	sdkgithub "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/scheduler"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/store"
)

// NewIssuesPoll returns a scheduler.PollFunc that polls owner/repo's issues
// (GitHub's Issues API also returns pull requests — those are filtered out)
// for changes since cursor, using GitHub's server-side `since` filter
// (sdkgithub.ListIssuesInput.Since) so each tick after the first only
// fetches what actually changed.
func NewIssuesPoll(client *github.Client, owner, repo, source, eventType string) scheduler.PollFunc {
	return func(ctx context.Context, cursor store.Cursor) ([]store.Event, store.Cursor, error) {
		since, lastNumber := decodeCursor(cursor.Value)

		var events []store.Event
		newSince, newNumber := since, lastNumber

		for page := 1; ; {
			issues, resp, err := sdkgithub.ListIssues(ctx, client, sdkgithub.ListIssuesInput{
				Owner: owner, Repo: repo, State: "all",
				Sort: "updated", Direction: "asc", Since: since,
				Page: page, PerPage: 100,
			})
			if err != nil {
				return nil, cursor, fmt.Errorf("%s: 이슈 폴링 실패: %w", source, err)
			}

			for _, iss := range issues {
				if iss.IsPullRequest() {
					continue
				}
				updated := iss.GetUpdatedAt().Time
				number := int64(iss.GetNumber())
				if updated.Equal(since) && number <= lastNumber {
					continue // 이전 tick에서 이미 처리한 항목 (since는 경계값을 포함)
				}

				payload, err := json.Marshal(iss)
				if err != nil {
					return nil, cursor, fmt.Errorf("%s: 이슈 #%d 직렬화 실패: %w", source, iss.GetNumber(), err)
				}
				events = append(events, store.Event{
					Source: source, Type: eventType, Payload: payload, OccurredAt: updated,
				})
				newSince, newNumber = updated, number
			}

			if resp.NextPage == 0 {
				break
			}
			page = resp.NextPage
		}

		return events, store.Cursor{Value: encodeCursor(newSince, newNumber)}, nil
	}
}
