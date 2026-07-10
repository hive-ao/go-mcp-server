// @author Seok Kyun. Choi.
// @since 2026-07-09
package poll

import "testing"

func TestValidateSelectQueryAcceptsWellFormedSelect(t *testing.T) {
	if err := validateSelectQuery(testQuery); err != nil {
		t.Errorf("validateSelectQuery() error = %v, want nil", err)
	}
}

func TestValidateSelectQueryAcceptsTrailingSemicolon(t *testing.T) {
	if err := validateSelectQuery(testQuery + ";"); err != nil {
		t.Errorf("validateSelectQuery() error = %v, want nil for a single trailing semicolon", err)
	}
}

func TestValidateSelectQueryRejectsEmpty(t *testing.T) {
	if err := validateSelectQuery("   "); err == nil {
		t.Error("validateSelectQuery() error = nil, want error for an empty query")
	}
}

func TestValidateSelectQueryRejectsNonSelectStatements(t *testing.T) {
	cases := []string{
		"DELETE FROM `orders` WHERE `id` > ?",
		"UPDATE `orders` SET `status` = 'x' WHERE `id` > ?",
		"DROP TABLE `orders`",
		"INSERT INTO `orders` VALUES (?, ?, ?, ?)",
	}
	for _, c := range cases {
		if err := validateSelectQuery(c); err == nil {
			t.Errorf("validateSelectQuery(%q) error = nil, want error", c)
		}
	}
}

func TestValidateSelectQueryRejectsStackedStatements(t *testing.T) {
	if err := validateSelectQuery(testQuery + "; DROP TABLE `orders`;"); err == nil {
		t.Error("validateSelectQuery() error = nil, want error for a stacked second statement")
	}
}

func TestValidateSelectQueryRejectsForbiddenKeywordInSelect(t *testing.T) {
	// A SELECT that smuggles a mutating statement via a subquery-looking
	// clause should still be rejected by the keyword scan even without a
	// semicolon.
	if err := validateSelectQuery("SELECT * FROM `orders` WHERE `id` > ? AND (SELECT 1) LIMIT ? -- DROP TABLE orders"); err == nil {
		t.Error("validateSelectQuery() error = nil, want error for a query containing DROP")
	}
}

func TestValidateSelectQueryRejectsWrongPlaceholderCount(t *testing.T) {
	if err := validateSelectQuery("SELECT * FROM `orders` WHERE `id` > ? LIMIT ?"); err == nil {
		t.Error("validateSelectQuery() error = nil, want error for only 2 placeholders")
	}
}

func TestValidateSelectQueryDoesNotFlagColumnNamesContainingKeywords(t *testing.T) {
	// "created_at" contains "create" as a substring but not as a whole
	// word, and must not be rejected by the keyword scan.
	query := "SELECT `created_at` FROM `orders` " +
		"WHERE `created_at` > ? OR (`created_at` = ? AND `id` > ?) " +
		"ORDER BY `created_at`, `id` LIMIT ?"
	if err := validateSelectQuery(query); err != nil {
		t.Errorf("validateSelectQuery() error = %v, want nil for a column merely containing a keyword substring", err)
	}
}
