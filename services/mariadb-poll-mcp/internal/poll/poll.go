// @author Seok Kyun. Choi.
// @since 2026-07-09

// Package poll implements a generic MariaDB poller as a scheduler.PollFunc.
// The query itself is an operator-supplied template (validated to be a
// single SELECT, see validate.go) rather than something this package
// builds from a table/column config — that lets an operator join other
// tables, add extra WHERE filters, or select specific columns, while this
// package still owns the (timestamp, primary key) cursor so rows sharing
// the same timestamp are never skipped.
package poll

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/syakuis/pkg/eventmcp/scheduler"
	"github.com/syakuis/pkg/eventmcp/store"
)

// Config configures a poller driven by an operator-supplied query template.
type Config struct {
	DB *sql.DB
	// Query is the full SELECT statement to run each poll tick. It must
	// contain exactly 4 "?" placeholders bound, in order, to: the cursor's
	// last-seen timestamp, that same timestamp again (for the tie-break
	// equality check), the cursor's last-seen PK, and the row LIMIT. See
	// validateSelectQuery for what's rejected.
	Query           string
	TimestampColumn string
	PKColumn        string
	Source          string
	EventType       string
	// BatchSize caps rows fetched per poll tick. Defaults to 500.
	BatchSize int
}

// New validates cfg.Query and returns a scheduler.PollFunc that runs it for
// rows changed since cursor, returning them as normalized events along with
// the (timestamp, pk) cursor to resume from on the next tick. Only PK
// columns whose values compare correctly against a string bind parameter
// (numeric auto-increment columns) are supported.
func New(cfg Config) (scheduler.PollFunc, error) {
	if err := validateSelectQuery(cfg.Query); err != nil {
		return nil, fmt.Errorf("폴링 쿼리가 올바르지 않습니다: %w", err)
	}

	batch := cfg.BatchSize
	if batch <= 0 {
		batch = 500
	}

	return func(ctx context.Context, cursor store.Cursor) ([]store.Event, store.Cursor, error) {
		lastTS, lastPK := decodeCursor(cursor.Value)

		rows, err := cfg.DB.QueryContext(ctx, cfg.Query, lastTS, lastTS, lastPK, batch)
		if err != nil {
			return nil, cursor, fmt.Errorf("폴링 쿼리 실행 실패: %w", err)
		}
		defer rows.Close()

		records, err := scanRows(rows)
		if err != nil {
			return nil, cursor, err
		}
		if len(records) == 0 {
			return nil, cursor, nil
		}

		events := make([]store.Event, 0, len(records))
		newTS, newPK := lastTS, lastPK
		for _, rec := range records {
			ts, err := parseTimestamp(rec[cfg.TimestampColumn])
			if err != nil {
				return nil, cursor, fmt.Errorf("%s 컬럼을 시각으로 해석할 수 없습니다: %w", cfg.TimestampColumn, err)
			}

			payload, err := json.Marshal(rec)
			if err != nil {
				return nil, cursor, fmt.Errorf("행을 직렬화할 수 없습니다: %w", err)
			}

			events = append(events, store.Event{
				Source:     cfg.Source,
				Type:       cfg.EventType,
				Payload:    payload,
				OccurredAt: ts,
			})
			newTS, newPK = ts, fmt.Sprint(rec[cfg.PKColumn])
		}

		return events, store.Cursor{Value: encodeCursor(newTS, newPK)}, nil
	}, nil
}

func scanRows(rows *sql.Rows) ([]map[string]any, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var records []map[string]any
	for rows.Next() {
		values := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}

		rec := make(map[string]any, len(cols))
		for i, col := range cols {
			rec[col] = normalizeValue(values[i])
		}
		records = append(records, rec)
	}
	return records, rows.Err()
}

// normalizeValue converts driver []byte values (how many drivers return
// TEXT/VARCHAR columns) into plain strings so the JSON payload doesn't
// base64-encode them.
func normalizeValue(v any) any {
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return v
}

var timestampLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02 15:04:05.999999",
	"2006-01-02 15:04:05",
	"2006-01-02",
}

// parseTimestamp accepts either a time.Time (when the DSN sets
// parseTime=true) or a string in a common MySQL datetime layout.
func parseTimestamp(v any) (time.Time, error) {
	switch t := v.(type) {
	case time.Time:
		return t, nil
	case string:
		for _, layout := range timestampLayouts {
			if ts, err := time.Parse(layout, t); err == nil {
				return ts, nil
			}
		}
		return time.Time{}, fmt.Errorf("알 수 없는 타임스탬프 형식: %q", t)
	default:
		return time.Time{}, fmt.Errorf("타임스탬프 컬럼 값 타입이 지원되지 않습니다: %T", v)
	}
}

const cursorSep = "|"

// epoch is the "beginning of time" sentinel used before any cursor has been
// persisted. It sits just after MySQL TIMESTAMP's minimum value
// (1970-01-01 00:00:01 UTC) so the first poll's WHERE clause is valid
// whether TimestampColumn is DATETIME or TIMESTAMP.
var epoch = time.Unix(1, 0).UTC()

func encodeCursor(ts time.Time, pk string) string {
	return ts.UTC().Format(time.RFC3339Nano) + cursorSep + pk
}

func decodeCursor(v string) (time.Time, string) {
	if v == "" {
		return epoch, ""
	}
	ts, pk, found := strings.Cut(v, cursorSep)
	if !found {
		return epoch, ""
	}
	parsed, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return epoch, ""
	}
	return parsed, pk
}
