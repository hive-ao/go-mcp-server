// @author Seok Kyun. Choi.
// @since 2026-07-09
package poll

import (
	"context"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/syakuis/pkg/eventmcp/store"
)

const testQuery = "SELECT * FROM `orders` " +
	"WHERE `updated_at` > ? OR (`updated_at` = ? AND `id` > ?) " +
	"ORDER BY `updated_at`, `id` LIMIT ?"

func TestPollFuncFetchesRowsAndAdvancesCursor(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "updated_at", "status"}).
		AddRow(int64(1), "2026-07-09 10:00:00", "shipped").
		AddRow(int64(2), "2026-07-09 10:00:00", "cancelled")

	mock.ExpectQuery("SELECT \\* FROM `orders`").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), 500).
		WillReturnRows(rows)

	pollFn, err := New(Config{
		DB:              db,
		Query:           testQuery,
		TimestampColumn: "updated_at",
		PKColumn:        "id",
		Source:          "mariadb",
		EventType:       "row_changed",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	events, next, err := pollFn(context.Background(), store.Cursor{})
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("len(events) = %d, want 2", len(events))
	}
	if events[0].Source != "mariadb" || events[0].Type != "row_changed" {
		t.Errorf("events[0] = %+v, want Source=mariadb Type=row_changed", events[0])
	}
	wantTS := time.Date(2026, 7, 9, 10, 0, 0, 0, time.UTC)
	if !events[0].OccurredAt.Equal(wantTS) {
		t.Errorf("OccurredAt = %v, want %v", events[0].OccurredAt, wantTS)
	}
	if next.Value == "" {
		t.Error("cursor was not advanced")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPollFuncReturnsUnchangedCursorWhenNoRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "updated_at"})
	mock.ExpectQuery("SELECT \\* FROM `orders`").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), 500).
		WillReturnRows(rows)

	pollFn, err := New(Config{DB: db, Query: testQuery, TimestampColumn: "updated_at", PKColumn: "id", Source: "mariadb", EventType: "row_changed"})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	cursor := store.Cursor{Value: "2026-07-09T00:00:00Z|5"}
	events, next, err := pollFn(context.Background(), cursor)
	if err != nil {
		t.Fatalf("poll error = %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("len(events) = %d, want 0", len(events))
	}
	if next != cursor {
		t.Errorf("next cursor = %+v, want unchanged %+v", next, cursor)
	}
}

func TestNewRejectsNonSelectQuery(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	_, err = New(Config{DB: db, Query: "DELETE FROM `orders` WHERE 1=1"})
	if err == nil {
		t.Error("New() error = nil, want error for a non-SELECT query")
	}
}

func TestCursorRoundTrip(t *testing.T) {
	ts := time.Date(2026, 7, 9, 12, 30, 0, 0, time.UTC)
	encoded := encodeCursor(ts, "42")

	gotTS, gotPK := decodeCursor(encoded)
	if !gotTS.Equal(ts) {
		t.Errorf("decoded ts = %v, want %v", gotTS, ts)
	}
	if gotPK != "42" {
		t.Errorf("decoded pk = %q, want %q", gotPK, "42")
	}
}

func TestDecodeCursorEmptyReturnsEpoch(t *testing.T) {
	ts, pk := decodeCursor("")
	if !ts.Equal(epoch) {
		t.Errorf("ts = %v, want epoch %v", ts, epoch)
	}
	if pk != "" {
		t.Errorf("pk = %q, want empty", pk)
	}
}

func TestParseTimestampAcceptsCommonLayouts(t *testing.T) {
	cases := []string{
		"2026-07-09T10:00:00Z",
		"2026-07-09 10:00:00",
		"2026-07-09 10:00:00.123456",
		"2026-07-09",
	}
	for _, c := range cases {
		if _, err := parseTimestamp(c); err != nil {
			t.Errorf("parseTimestamp(%q) error = %v", c, err)
		}
	}
}

func TestParseTimestampRejectsUnknownFormat(t *testing.T) {
	if _, err := parseTimestamp("not-a-date"); err == nil {
		t.Error("parseTimestamp() error = nil, want error for garbage input")
	}
	if _, err := parseTimestamp(42); err == nil {
		t.Error("parseTimestamp() error = nil, want error for unsupported type")
	}
}
