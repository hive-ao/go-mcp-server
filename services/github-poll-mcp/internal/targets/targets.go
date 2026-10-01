// @author Seok Kyun. Choi.
// @since 2026-07-19

// Package targets converts config.Target definitions into scheduler.Target
// values that pkg/eventmcp/scheduler.Manager can run — this is the one
// place that actually knows how a poll target maps to a GitHub API client
// and resource-specific PollFunc (internal/poll). Everything else involved
// in running multiple targets concurrently and reconciling them against a
// changing config file is generic and lives in pkg/eventmcp/scheduler.
package targets

import (
	"fmt"
	"os"

	sdkgithub "github.com/hive-ao/go-integrations-sdk/pkg/github"

	"github.com/hive-ao/go-mcp-server/services/github-poll-mcp/internal/config"
	"github.com/hive-ao/go-mcp-server/services/github-poll-mcp/internal/poll"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/scheduler"
)

// clientTimeoutSeconds bounds each GitHub API call this service makes.
const clientTimeoutSeconds = 30

// Build converts cfgTargets into scheduler.Target values, one
// *github.Client per target (built fresh each call — go-github's client
// wraps only an *http.Client, so there is no connection state worth
// preserving across Reconcile calls). cfgTargets must already have passed
// config.Config.Validate.
func Build(cfgTargets []config.Target) ([]scheduler.Target, error) {
	result := make([]scheduler.Target, 0, len(cfgTargets))
	for _, ct := range cfgTargets {
		interval, err := ct.Interval()
		if err != nil {
			return nil, fmt.Errorf("%s: poll_interval을 해석할 수 없습니다: %w", ct.ID, err)
		}

		client, err := sdkgithub.NewClient(os.Getenv(ct.TokenEnv), clientTimeoutSeconds)
		if err != nil {
			return nil, fmt.Errorf("%s: GitHub 클라이언트 생성 실패: %w", ct.ID, err)
		}

		var pollFn scheduler.PollFunc
		switch ct.Resource {
		case config.ResourceIssues:
			pollFn = poll.NewIssuesPoll(client, ct.Owner, ct.Repo, ct.ID, ct.EventTypeOrDefault())
		case config.ResourcePullRequests:
			pollFn = poll.NewPullRequestsPoll(client, ct.Owner, ct.Repo, ct.ID, ct.EventTypeOrDefault())
		case config.ResourceWorkflowRuns:
			pollFn = poll.NewWorkflowRunsPoll(client, ct.Owner, ct.Repo, ct.ID, ct.EventTypeOrDefault())
		default:
			// unreachable: config.Config.Validate already rejects unknown resources
			return nil, fmt.Errorf("%s: 알 수 없는 resource: %q", ct.ID, ct.Resource)
		}

		result = append(result, scheduler.Target{
			ID:          ct.ID,
			Interval:    interval,
			Fingerprint: ct.Fingerprint(),
			Poll:        pollFn,
		})
	}
	return result, nil
}
