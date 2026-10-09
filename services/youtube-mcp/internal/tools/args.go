// @author Seok Kyun. Choi.
// @since 2026-10-09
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

// appendPtr appends flag/value to args when value is non-nil, so an explicit
// empty string (clear the field) is distinguishable from "leave unchanged".
func appendPtr(args []string, flag string, value *string) []string {
	if value == nil {
		return args
	}
	return append(args, flag, *value)
}
