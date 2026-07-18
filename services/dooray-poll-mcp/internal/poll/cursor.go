// @author Seok Kyun. Choi.
// @since 2026-07-19

// Package poll implements dooray-poll-mcp's scheduler.PollFunc for polling
// a project's tasks (posts) via go-integrations-sdk/pkg/dooray rather than
// calling the Dooray API directly (see CLAUDE.local.md).
package poll

import (
	"strconv"
	"strings"
	"time"
)

const cursorSep = "|"

// encodeCursor packs a (last-seen time, last-seen post number) pair into
// the opaque string store.Cursor.Value carries between poll ticks. The post
// number (the numeric suffix of Task.PostNumber, e.g. "DEV/42" -> 42)
// tie-breaks items sharing the same timestamp, mirroring
// mariadb-poll-mcp's (timestamp, pk) composite cursor.
func encodeCursor(ts time.Time, number int) string {
	return ts.UTC().Format(time.RFC3339Nano) + cursorSep + strconv.Itoa(number)
}

// decodeCursor unpacks a value produced by encodeCursor. An empty or
// malformed value decodes to the zero time and number 0, meaning "no
// cursor yet" — callers treat a zero time as "fetch everything" (full
// backfill on first poll, since the updatedAt range filter is omitted for
// a zero time.Time).
func decodeCursor(v string) (time.Time, int) {
	if v == "" {
		return time.Time{}, 0
	}
	ts, num, found := strings.Cut(v, cursorSep)
	if !found {
		return time.Time{}, 0
	}
	parsedTS, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return time.Time{}, 0
	}
	parsedNum, err := strconv.Atoi(num)
	if err != nil {
		parsedNum = 0
	}
	return parsedTS, parsedNum
}

// postNumberSuffix extracts the numeric sequence from a Task.PostNumber
// value formatted as "<projectCode>/<number>" (e.g. "DEV/42" -> 42). It
// returns 0 if postNumber doesn't contain "/" or the suffix isn't numeric.
func postNumberSuffix(postNumber string) int {
	_, num, found := strings.Cut(postNumber, "/")
	if !found {
		return 0
	}
	n, err := strconv.Atoi(num)
	if err != nil {
		return 0
	}
	return n
}
