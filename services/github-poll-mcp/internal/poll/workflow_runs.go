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

// NewWorkflowRunsPoll returns a scheduler.PollFunc that polls owner/repo's
// GitHub Actions workflow runs for changes since cursor, using the
// server-side `created` date-qualifier filter
// (sdkgithub.ListWorkflowRunsInput.Created). Note this filters by each
// run's *creation* time, not its last update — GitHub's List Workflow Runs
// endpoint has no updated-time filter at all (see
// go-integrations-sdk/pkg/github). A run whose status keeps changing long
// after it was created (rare) could stop being re-fetched once its
// created_at falls behind the polling cursor; this is an inherent API
// limitation, not something this package works around.
//
// The endpoint's result ordering isn't a documented/configurable contract
// (unlike issues/PRs, which accept Sort/Direction), so this tracks the
// cursor by comparing every item rather than assuming any particular order.
func NewWorkflowRunsPoll(client *github.Client, owner, repo, source, eventType string) scheduler.PollFunc {
	return func(ctx context.Context, cursor store.Cursor) ([]store.Event, store.Cursor, error) {
		since, lastID := decodeCursor(cursor.Value)

		created := ""
		if !since.IsZero() {
			created = ">=" + since.UTC().Format("2006-01-02T15:04:05Z")
		}

		var events []store.Event
		newSince, newID := since, lastID

		for page := 1; ; {
			result, resp, err := sdkgithub.ListWorkflowRuns(ctx, client, sdkgithub.ListWorkflowRunsInput{
				Owner: owner, Repo: repo, Created: created,
				Page: page, PerPage: 100,
			})
			if err != nil {
				return nil, cursor, fmt.Errorf("%s: 워크플로우 실행 폴링 실패: %w", source, err)
			}

			for _, run := range result.WorkflowRuns {
				createdAt := run.GetCreatedAt().Time
				id := run.GetID()
				if createdAt.Equal(since) && id <= lastID {
					continue // 이전 tick에서 이미 처리한 항목 (created는 경계값을 포함)
				}

				payload, err := json.Marshal(run)
				if err != nil {
					return nil, cursor, fmt.Errorf("%s: 워크플로우 실행 %d 직렬화 실패: %w", source, id, err)
				}
				events = append(events, store.Event{
					Source: source, Type: eventType, Payload: payload, OccurredAt: run.GetUpdatedAt().Time,
				})

				if createdAt.After(newSince) || (createdAt.Equal(newSince) && id > newID) {
					newSince, newID = createdAt, id
				}
			}

			if resp.NextPage == 0 {
				break
			}
			page = resp.NextPage
		}

		return events, store.Cursor{Value: encodeCursor(newSince, newID)}, nil
	}
}
