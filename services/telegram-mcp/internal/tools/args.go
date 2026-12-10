// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import "strconv"

// appendString appends flag/value to args, skipping the empty value.
func appendString(args []string, flag, value string) []string {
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

// appendBool appends flag as a boolean switch to args when value is true.
func appendBool(args []string, flag string, value bool) []string {
	if !value {
		return args
	}
	return append(args, flag)
}

// appendEach appends flag/value once per non-empty value (repeatable flags).
func appendEach(args []string, flag string, values []string) []string {
	for _, v := range values {
		if v != "" {
			args = append(args, flag, v)
		}
	}
	return args
}

// positional appends "--" and then the positional arguments. Telegram group
// and channel ids are negative (-100…) and would otherwise be read as flags;
// climcp.Run puts its own flags before the "--".
func positional(args []string, pos ...string) []string {
	return append(append(args, "--"), pos...)
}
