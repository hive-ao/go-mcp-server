// @author Seok Kyun. Choi.
// @since 2026-08-23
package tools

import "strconv"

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

// appendInt64 appends flag/value to args, skipping the zero value.
func appendInt64(args []string, flag string, value int64) []string {
	if value == 0 {
		return args
	}
	return append(args, flag, strconv.FormatInt(value, 10))
}
