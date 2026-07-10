// @author Seok Kyun. Choi.
// @since 2026-07-09

// Package targets converts config.Target definitions into
// scheduler.Target values that pkg/eventmcp/scheduler.Manager can run —
// this is the one place that actually knows how a poll target maps to a
// MariaDB connection and query (internal/poll). Everything else involved
// in running multiple targets concurrently and reconciling them against a
// changing config file is generic and lives in pkg/eventmcp/scheduler.
package targets

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/syakuis/mariadb-poll-mcp/internal/config"
	"github.com/syakuis/mariadb-poll-mcp/internal/poll"
	"github.com/syakuis/pkg/eventmcp/scheduler"
)

// Build converts cfgTargets into scheduler.Target values, one *sql.DB per
// target. Each target's query is validated via poll.New (SELECT-only
// whitelist, see internal/poll/validate.go) before Build returns — a
// mistake in any one target fails the whole call, so cmd/main.go's caller
// can leave previously running targets untouched rather than applying a
// partially broken config. cfgTargets must already have passed
// config.Config.Validate.
func Build(cfgTargets []config.Target) ([]scheduler.Target, error) {
	result := make([]scheduler.Target, 0, len(cfgTargets))
	for _, ct := range cfgTargets {
		interval, err := ct.Interval()
		if err != nil {
			return nil, fmt.Errorf("%s: poll_interval을 해석할 수 없습니다: %w", ct.ID, err)
		}

		db, err := sql.Open("mysql", ct.DSN)
		if err != nil {
			return nil, fmt.Errorf("%s: MariaDB 연결 실패: %w", ct.ID, err)
		}

		pollFn, err := poll.New(poll.Config{
			DB:              db,
			Query:           ct.Query,
			TimestampColumn: ct.TimestampColumn,
			PKColumn:        ct.PKColumn,
			Source:          ct.ID,
			EventType:       ct.EventTypeOrDefault(),
		})
		if err != nil {
			db.Close()
			return nil, fmt.Errorf("%s: %w", ct.ID, err)
		}

		result = append(result, scheduler.Target{
			ID:          ct.ID,
			Interval:    interval,
			Fingerprint: ct.Fingerprint(),
			Poll:        pollFn,
			Closer:      db,
		})
	}
	return result, nil
}
