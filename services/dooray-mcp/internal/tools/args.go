// @author Seok Kyun. Choi.
// @since 2026-07-08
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

func appendOptInt(args []string, flag string, value *int) []string {
	if value == nil {
		return args
	}
	return append(args, flag, strconv.Itoa(*value))
}

func appendOptStr(args []string, flag string, value *string) []string {
	if value == nil {
		return args
	}
	return append(args, flag, *value)
}

func appendOptStrSlice(args []string, flag string, values *[]string) []string {
	if values == nil {
		return args
	}
	return appendStrSlice(args, flag, *values)
}

// appendStrSlice appends flag/value once per entry in values.
func appendStrSlice(args []string, flag string, values []string) []string {
	for _, v := range values {
		args = append(args, flag, v)
	}
	return args
}

// appendOptBool appends flag with an explicit true/false value only when set
// is non-nil, for tri-state CLI flags where "not provided" differs from
// "explicitly false". pflag bool flags only accept an explicit value via the
// single-token "--flag=value" form, not a separate "--flag" "value" pair.
func appendOptBool(args []string, flag string, set *bool) []string {
	if set == nil {
		return args
	}
	return append(args, flag+"="+strconv.FormatBool(*set))
}
