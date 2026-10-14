// @author Seok Kyun. Choi.
// @since 2026-10-10
package climcp

// ProfileInput is embedded in a tool's input struct to give the tool an
// optional "profile" input. The Register*CLITool helpers then pass the value
// to the CLI as the global "--profile <name>" flag; an empty value adds
// nothing, so the CLI uses its default profile.
type ProfileInput struct {
	Profile string `json:"profile,omitempty" jsonschema:"CLI profile name (one profile per host/account). Omit for the default profile. If several hosts are configured, call profile_list to choose; when the user gives a URL, use the profile for that host"`
}

// CLIProfile returns the selected profile name, or "" for the default.
func (p ProfileInput) CLIProfile() string { return p.Profile }

// profiled is implemented by inputs that embed ProfileInput.
type profiled interface{ CLIProfile() string }

// withProfile prepends the global "--profile <name>" flag to args when in
// selects a profile. It goes first so a trailing positional argument (such as
// the temp file path) stays last.
func withProfile[In any](in In, args []string) []string {
	p, ok := any(in).(profiled)
	if !ok || p.CLIProfile() == "" {
		return args
	}
	return append([]string{"--profile", p.CLIProfile()}, args...)
}
