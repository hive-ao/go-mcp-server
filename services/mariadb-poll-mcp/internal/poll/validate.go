// @author Seok Kyun. Choi.
// @since 2026-07-09
package poll

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// wantPlaceholders is the number of "?" bind parameters every query
// template must contain, in this fixed order: timestamp cursor, timestamp
// cursor (again, for the tie-break equality check), pk cursor, LIMIT.
const wantPlaceholders = 4

// forbiddenKeywords blocks statement types other than SELECT. This is a
// heuristic whole-word check, not a real SQL parser — config.yaml is
// operator-trusted input, so the goal is catching mistakes (a pasted
// DELETE, an accidental multi-statement paste), not defending against a
// malicious query author.
var forbiddenKeywords = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bINSERT\b`),
	regexp.MustCompile(`(?i)\bUPDATE\b`),
	regexp.MustCompile(`(?i)\bDELETE\b`),
	regexp.MustCompile(`(?i)\bDROP\b`),
	regexp.MustCompile(`(?i)\bALTER\b`),
	regexp.MustCompile(`(?i)\bCREATE\b`),
	regexp.MustCompile(`(?i)\bTRUNCATE\b`),
	regexp.MustCompile(`(?i)\bREPLACE\b`),
	regexp.MustCompile(`(?i)\bGRANT\b`),
	regexp.MustCompile(`(?i)\bREVOKE\b`),
	regexp.MustCompile(`(?i)\bCALL\b`),
	regexp.MustCompile(`(?i)\bEXEC(UTE)?\b`),
	regexp.MustCompile(`(?i)\bMERGE\b`),
	regexp.MustCompile(`(?i)\bSET\b`),
	regexp.MustCompile(`(?i)\bLOAD\b`),
	regexp.MustCompile(`(?i)\bOUTFILE\b`),
	regexp.MustCompile(`(?i)\bDUMPFILE\b`),
}

// validateSelectQuery whitelists query as a single SELECT statement with
// exactly wantPlaceholders "?" bind parameters. It rejects anything else:
// non-SELECT statements, stacked statements (a second statement after a
// semicolon), and a bind parameter count that wouldn't match the
// (timestamp, timestamp, pk, limit) arguments New always passes.
func validateSelectQuery(query string) error {
	trimmed := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(query), ";"))
	if trimmed == "" {
		return errors.New("query가 비어 있습니다")
	}
	if strings.Contains(trimmed, ";") {
		return errors.New("query에 세미콜론으로 구분된 여러 문장을 쓸 수 없습니다 (SELECT 하나만 허용)")
	}
	if !strings.HasPrefix(strings.ToUpper(trimmed), "SELECT") {
		return errors.New("query는 SELECT 문만 허용됩니다")
	}
	for _, re := range forbiddenKeywords {
		if re.MatchString(trimmed) {
			return fmt.Errorf("query에 허용되지 않는 키워드가 포함되어 있습니다: %s", re.String())
		}
	}
	if n := strings.Count(trimmed, "?"); n != wantPlaceholders {
		return fmt.Errorf(
			"query에는 ? 플레이스홀더가 정확히 %d개(타임스탬프, 타임스탬프, PK, LIMIT 순) 있어야 합니다 (현재 %d개)",
			wantPlaceholders, n,
		)
	}
	return nil
}
