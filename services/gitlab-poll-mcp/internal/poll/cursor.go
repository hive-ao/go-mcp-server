// @author Seok Kyun. Choi.
// @since 2026-07-19

// Package poll implements gitlab-poll-mcp's scheduler.PollFunc
// implementations, one per GitLab resource type (issues, merge requests).
// Each polls via go-integrations-sdk/pkg/gitlab rather than calling the
// GitLab API directly (see CLAUDE.local.md).
package poll

import (
	"strconv"
	"strings"
	"time"
)

const cursorSep = "|"

// encodeCursor packs a (last-seen time, last-seen IID) pair into the opaque
// string store.Cursor.Value carries between poll ticks. IID tie-breaks
// items sharing the same timestamp, mirroring mariadb-poll-mcp's
// (timestamp, pk) composite cursor.
func encodeCursor(ts time.Time, iid int) string {
	return ts.UTC().Format(time.RFC3339Nano) + cursorSep + strconv.Itoa(iid)
}

// decodeCursor unpacks a value produced by encodeCursor. An empty or
// malformed value decodes to the zero time and IID 0, meaning "no cursor
// yet" — callers treat a zero time as "fetch everything" (full backfill on
// first poll, since UpdatedAfter is omitted for a zero time.Time).
func decodeCursor(v string) (time.Time, int) {
	if v == "" {
		return time.Time{}, 0
	}
	ts, iid, found := strings.Cut(v, cursorSep)
	if !found {
		return time.Time{}, 0
	}
	parsedTS, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return time.Time{}, 0
	}
	parsedIID, err := strconv.Atoi(iid)
	if err != nil {
		parsedIID = 0
	}
	return parsedTS, parsedIID
}
