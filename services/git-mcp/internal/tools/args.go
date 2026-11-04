// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

// baseDirArgs builds the CLI arguments for a pass-through git-cli
// invocation. --baseDir must be the very first token — git-cli's root
// command has flag parsing disabled and only recognizes a leading
// "--baseDir <value>" pair before treating the rest as the git command
// itself (see go-platform-cli/cli/git's internal/cli/root.go splitBaseDir).
func baseDirArgs(baseDir string, rest ...string) []string {
	return append([]string{"--baseDir", baseDir}, rest...)
}

// appendStr appends flag/value to args, skipping empty values.
func appendStr(args []string, flag, value string) []string {
	if value == "" {
		return args
	}
	return append(args, flag, value)
}

// appendBool appends flag to args when value is true.
func appendBool(args []string, flag string, value bool) []string {
	if !value {
		return args
	}
	return append(args, flag)
}
