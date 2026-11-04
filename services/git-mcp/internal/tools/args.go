// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

// baseDirArgs builds the CLI arguments for a pass-through git-cli
// invocation. --path must be the very first token — git-cli's root command
// has flag parsing disabled and only recognizes a leading "--path <value>"
// pair before treating the rest as the git command itself (see
// go-platform-cli/cli/git internal/cli/root.go). git-cli renamed --baseDir
// to --path; the old flag is not recognized (it made every tool fail with
// "등록된 저장소가 없습니다").
func baseDirArgs(baseDir string, rest ...string) []string {
	return append([]string{"--path", baseDir}, rest...)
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
