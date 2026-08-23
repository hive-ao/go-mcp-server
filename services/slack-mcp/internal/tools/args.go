// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import (
	"strconv"
	"strings"
)

// appendStr appends flag/value to args, skipping empty values.
func appendStr(args []string, flag, value string) []string {
	if value == "" {
		return args
	}
	return append(args, flag, value)
}

// appendInt appends flag/value to args, skipping the zero value.
func appendInt(args []string, flag string, value int) []string {
	if value == 0 {
		return args
	}
	return append(args, flag, strconv.Itoa(value))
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
