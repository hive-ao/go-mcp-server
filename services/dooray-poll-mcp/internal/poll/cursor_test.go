// @author Seok Kyun. Choi.
// @since 2026-07-19
package poll

import (
	"testing"
	"time"
)

func TestCursorRoundTrip(t *testing.T) {
	ts := time.Date(2026, 7, 19, 12, 30, 0, 0, time.UTC)
	encoded := encodeCursor(ts, 42)

	gotTS, gotNumber := decodeCursor(encoded)
	if !gotTS.Equal(ts) {
		t.Errorf("decoded ts = %v, want %v", gotTS, ts)
	}
	if gotNumber != 42 {
		t.Errorf("decoded number = %d, want 42", gotNumber)
	}
}

func TestDecodeCursorEmptyReturnsZero(t *testing.T) {
	ts, number := decodeCursor("")
	if !ts.IsZero() {
		t.Errorf("ts = %v, want zero", ts)
	}
	if number != 0 {
		t.Errorf("number = %d, want 0", number)
	}
}

func TestDecodeCursorMalformedReturnsZero(t *testing.T) {
	for _, v := range []string{"not-a-cursor", "2026-07-19T00:00:00Z", "garbage|garbage"} {
		ts, number := decodeCursor(v)
		if !ts.IsZero() || number != 0 {
			t.Errorf("decodeCursor(%q) = (%v, %d), want zero value", v, ts, number)
		}
	}
}

func TestPostNumberSuffix(t *testing.T) {
	cases := map[string]int{
		"DEV/42":  42,
		"DEV/1":   1,
		"nope":    0,
		"":        0,
		"DEV/abc": 0,
	}
	for in, want := range cases {
		if got := postNumberSuffix(in); got != want {
			t.Errorf("postNumberSuffix(%q) = %d, want %d", in, got, want)
		}
	}
}
