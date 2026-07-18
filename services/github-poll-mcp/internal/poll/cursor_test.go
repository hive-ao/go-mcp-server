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

	gotTS, gotID := decodeCursor(encoded)
	if !gotTS.Equal(ts) {
		t.Errorf("decoded ts = %v, want %v", gotTS, ts)
	}
	if gotID != 42 {
		t.Errorf("decoded id = %d, want 42", gotID)
	}
}

func TestDecodeCursorEmptyReturnsZero(t *testing.T) {
	ts, id := decodeCursor("")
	if !ts.IsZero() {
		t.Errorf("ts = %v, want zero", ts)
	}
	if id != 0 {
		t.Errorf("id = %d, want 0", id)
	}
}

func TestDecodeCursorMalformedReturnsZero(t *testing.T) {
	for _, v := range []string{"not-a-cursor", "2026-07-19T00:00:00Z", "garbage|garbage"} {
		ts, id := decodeCursor(v)
		if !ts.IsZero() || id != 0 {
			t.Errorf("decodeCursor(%q) = (%v, %d), want zero value", v, ts, id)
		}
	}
}
