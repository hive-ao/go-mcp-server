// @author Seok Kyun. Choi.
// @since 2026-07-19

// Package poll implements github-poll-mcp's scheduler.PollFunc
// implementations, one per GitHub resource type (issues, pull requests,
// workflow runs). Each polls via go-integrations-sdk/pkg/github rather than
// calling the GitHub API directly (see CLAUDE.local.md).
package poll

import (
	"strconv"
	"strings"
	"time"
)

const cursorSep = "|"

// encodeCursor packs a (last-seen time, last-seen numeric ID) pair into the
// opaque string store.Cursor.Value carries between poll ticks. The numeric
// ID (issue/PR number or workflow run ID) tie-breaks items sharing the same
// timestamp, mirroring mariadb-poll-mcp's (timestamp, pk) composite cursor.
func encodeCursor(ts time.Time, id int64) string {
	return ts.UTC().Format(time.RFC3339Nano) + cursorSep + strconv.FormatInt(id, 10)
}

// decodeCursor unpacks a value produced by encodeCursor. An empty or
// malformed value decodes to the zero time and ID 0, meaning "no cursor
// yet" — callers treat a zero time as "fetch everything" (full backfill on
// first poll).
func decodeCursor(v string) (time.Time, int64) {
	if v == "" {
		return time.Time{}, 0
	}
	ts, id, found := strings.Cut(v, cursorSep)
	if !found {
		return time.Time{}, 0
	}
	parsedTS, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return time.Time{}, 0
	}
	parsedID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		parsedID = 0
	}
	return parsedTS, parsedID
}
