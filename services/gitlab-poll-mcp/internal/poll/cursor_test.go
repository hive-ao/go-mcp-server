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

	gotTS, gotIID := decodeCursor(encoded)
	if !gotTS.Equal(ts) {
		t.Errorf("decoded ts = %v, want %v", gotTS, ts)
	}
	if gotIID != 42 {
		t.Errorf("decoded iid = %d, want 42", gotIID)
	}
}

func TestDecodeCursorEmptyReturnsZero(t *testing.T) {
	ts, iid := decodeCursor("")
	if !ts.IsZero() {
		t.Errorf("ts = %v, want zero", ts)
	}
	if iid != 0 {
		t.Errorf("iid = %d, want 0", iid)
	}
}

func TestDecodeCursorMalformedReturnsZero(t *testing.T) {
	for _, v := range []string{"not-a-cursor", "2026-07-19T00:00:00Z", "garbage|garbage"} {
		ts, iid := decodeCursor(v)
		if !ts.IsZero() || iid != 0 {
			t.Errorf("decodeCursor(%q) = (%v, %d), want zero value", v, ts, iid)
		}
	}
}
