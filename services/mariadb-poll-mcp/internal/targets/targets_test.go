// @author Seok Kyun. Choi.
// @since 2026-07-09
package targets

import (
	"testing"

	"github.com/syakuis/mariadb-poll-mcp/internal/config"
)

const validQuery = "SELECT * FROM `orders` " +
	"WHERE `updated_at` > ? OR (`updated_at` = ? AND `id` > ?) " +
	"ORDER BY `updated_at`, `id` LIMIT ?"

func TestBuildConvertsValidTargets(t *testing.T) {
	cfgTargets := []config.Target{
		{
			ID:              "orders",
			DSN:             "user:pass@tcp(127.0.0.1:3306)/mydb",
			Query:           validQuery,
			TimestampColumn: "updated_at",
			PKColumn:        "id",
		},
	}

	got, err := Build(cfgTargets)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("len(got) = %d, want 1", len(got))
	}
	if got[0].ID != "orders" {
		t.Errorf("ID = %q, want %q", got[0].ID, "orders")
	}
	if got[0].Poll == nil {
		t.Error("Poll is nil")
	}
	if got[0].Closer == nil {
		t.Error("Closer is nil, want the opened *sql.DB")
	}
	t.Cleanup(func() { _ = got[0].Closer.Close() })
}

func TestBuildRejectsNonSelectQuery(t *testing.T) {
	cfgTargets := []config.Target{
		{ID: "orders", DSN: "user:pass@tcp(127.0.0.1:3306)/mydb", Query: "DELETE FROM orders"},
	}

	if _, err := Build(cfgTargets); err == nil {
		t.Error("Build() error = nil, want error for a non-SELECT query")
	}
}

func TestBuildProducesDistinctFingerprintsForDifferentTargets(t *testing.T) {
	cfgTargets := []config.Target{
		{ID: "a", DSN: "user:pass@tcp(127.0.0.1:3306)/db-a", Query: validQuery, TimestampColumn: "updated_at", PKColumn: "id"},
		{ID: "b", DSN: "user:pass@tcp(127.0.0.1:3306)/db-b", Query: validQuery, TimestampColumn: "updated_at", PKColumn: "id"},
	}

	got, err := Build(cfgTargets)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	t.Cleanup(func() {
		for _, g := range got {
			_ = g.Closer.Close()
		}
	})

	if got[0].Fingerprint == got[1].Fingerprint {
		t.Error("distinct targets produced the same Fingerprint")
	}
}
