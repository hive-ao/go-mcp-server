// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"strconv"
	"strings"
)

// appendInt appends flag/value to args, skipping the zero value.
func appendInt(args []string, flag string, value int) []string {
	if value == 0 {
		return args
	}
	return append(args, flag, strconv.Itoa(value))
}

// appendString appends flag/value to args, skipping the empty string.
func appendString(args []string, flag, value string) []string {
	if value == "" {
		return args
	}
	return append(args, flag, value)
}

// appendIntPtr appends flag/value to args when value is set, including an
// explicit 0 (which the CLI treats as "no limit").
func appendIntPtr(args []string, flag string, value *int) []string {
	if value == nil {
		return args
	}
	return append(args, flag, strconv.Itoa(*value))
}

// appendBool appends flag as a boolean switch to args when value is true.
func appendBool(args []string, flag string, value bool) []string {
	if !value {
		return args
	}
	return append(args, flag)
}

// joinComma joins values with commas, for CLI flags that take a
// comma-separated list (e.g. --types).
func joinComma(values []string) string {
	return strings.Join(values, ",")
}

// defaultMaxChars is the per-message text limit applied when the caller does
// not set max_chars, so long messages do not burn tokens by default.
const defaultMaxChars = 500

// maxCharsOrDefault returns the caller's max_chars, or defaultMaxChars when
// unset. An explicit 0 means "no truncation" and is passed through.
func maxCharsOrDefault(v *int) int {
	if v == nil {
		return defaultMaxChars
	}
	return *v
}
