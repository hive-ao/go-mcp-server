// @author Seok Kyun. Choi.
// @since 2026-07-19

// Package targets converts config.Target definitions into scheduler.Target
// values that pkg/eventmcp/scheduler.Manager can run — this is the one
// place that actually knows how a poll target maps to a Dooray API client
// and PollFunc (internal/poll). Everything else involved in running
// multiple targets concurrently and reconciling them against a changing
// config file is generic and lives in pkg/eventmcp/scheduler.
package targets

import (
	"fmt"
	"os"

	sdkdooray "github.com/hive-ao/go-integrations-sdk/pkg/dooray"

	"github.com/hive-ao/go-mcp-server/services/dooray-poll-mcp/internal/config"
	"github.com/hive-ao/go-mcp-server/services/dooray-poll-mcp/internal/poll"
	"github.com/hive-ao/go-mcp-server/pkg/eventmcp/scheduler"
)

// Build converts cfgTargets into scheduler.Target values, one
// *sdkdooray.Client per target (built fresh each call — it wraps only an
// *http.Client, so there is no connection state worth preserving across
// Reconcile calls). cfgTargets must already have passed config.Config.Validate.
func Build(cfgTargets []config.Target) ([]scheduler.Target, error) {
	result := make([]scheduler.Target, 0, len(cfgTargets))
	for _, ct := range cfgTargets {
		interval, err := ct.Interval()
		if err != nil {
			return nil, fmt.Errorf("%s: poll_interval을 해석할 수 없습니다: %w", ct.ID, err)
		}

		client := sdkdooray.New(ct.Host, os.Getenv(ct.TokenEnv))
		pollFn := poll.NewTasksPoll(client, ct.ProjectID, ct.ID, ct.EventTypeOrDefault())

		result = append(result, scheduler.Target{
			ID:          ct.ID,
			Interval:    interval,
			Fingerprint: ct.Fingerprint(),
			Poll:        pollFn,
		})
	}
	return result, nil
}
