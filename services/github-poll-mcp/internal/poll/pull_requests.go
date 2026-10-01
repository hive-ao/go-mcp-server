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

// NewPullRequestsPoll returns a scheduler.PollFunc that polls owner/repo's
// pull requests for changes since cursor. GitHub's PR list endpoint has no
// server-side time filter (unlike issues/workflow runs — see
// go-integrations-sdk's pkg/github/README.md) so this fetches pages sorted
// by Sort:"updated", Direction:"desc" and stops as soon as it reaches an
// item at or before cursor — cheap in steady state (usually one page), but
// the very first poll (empty cursor) pages through the repo's entire PR
// history once.
func NewPullRequestsPoll(client *github.Client, owner, repo, source, eventType string) scheduler.PollFunc {
	return func(ctx context.Context, cursor store.Cursor) ([]store.Event, store.Cursor, error) {
		since, lastNumber := decodeCursor(cursor.Value)

		var collected []*github.PullRequest
	loop:
		for page := 1; ; {
			prs, resp, err := sdkgithub.ListPullRequests(ctx, client, sdkgithub.ListPullRequestsInput{
				Owner: owner, Repo: repo, State: "all",
				Sort: "updated", Direction: "desc",
				Page: page, PerPage: 100,
			})
			if err != nil {
				return nil, cursor, fmt.Errorf("%s: PR 폴링 실패: %w", source, err)
			}

			for _, pr := range prs {
				updated := pr.GetUpdatedAt().Time
				number := int64(pr.GetNumber())
				if updated.Before(since) || (updated.Equal(since) && number <= lastNumber) {
					break loop // 내림차순 정렬이므로 여기서부턴 전부 이미 처리한 범위
				}
				collected = append(collected, pr)
			}

			if resp.NextPage == 0 {
				break
			}
			page = resp.NextPage
		}

		if len(collected) == 0 {
			return nil, cursor, nil
		}

		// collected is newest-first; the first element is the new cursor,
		// and events are appended in chronological (oldest-first) order.
		newSince, newNumber := collected[0].GetUpdatedAt().Time, int64(collected[0].GetNumber())
		events := make([]store.Event, 0, len(collected))
		for i := len(collected) - 1; i >= 0; i-- {
			pr := collected[i]
			payload, err := json.Marshal(pr)
			if err != nil {
				return nil, cursor, fmt.Errorf("%s: PR #%d 직렬화 실패: %w", source, pr.GetNumber(), err)
			}
			events = append(events, store.Event{
				Source: source, Type: eventType, Payload: payload, OccurredAt: pr.GetUpdatedAt().Time,
			})
		}

		return events, store.Cursor{Value: encodeCursor(newSince, newNumber)}, nil
	}
}
