// @author Seok Kyun. Choi.
// @since 2026-11-04

// Package tools registers terraform-mcp's tools, one per terraform-cli
// subcommand.
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// closedNote marks a tool whose terraform-cli command is irreversible.
// terraform-cli keeps it closed unless a person put the command path in
// ~/.config/hive-cli/allow.yaml (go-platform-cli pkg/guard); a closed call
// comes back as terraform-cli's not_allowed error before terraform runs. This
// server never reads or bypasses the file.
const closedNote = " — closed by default: runs only if a person allowed it in ~/.config/hive-cli/allow.yaml (never edit that file yourself; relay the refusal to the user)"

// DirInput is embedded in every tool input: the terraform working directory.
type DirInput struct {
	Dir string `json:"dir,omitempty" jsonschema:"terraform working directory on this machine (passed as -chdir; default: the server's working directory). Plan, var and state file paths are relative to it"`
}

// cmd starts an argument list for a terraform-cli command path with --dir.
func (d DirInput) cmd(path ...string) *args {
	return newArgs(path...).str("dir", d.Dir)
}

// VarsInput holds input variables shared by plan, apply, destroy and import.
type VarsInput struct {
	Vars     []string `json:"vars,omitempty" jsonschema:"input variables name=value"`
	VarFiles []string `json:"var_files,omitempty" jsonschema:"variable files (relative to dir)"`
}

func (v VarsInput) add(a *args) *args {
	return a.strs("var", v.Vars).strs("var-file", v.VarFiles)
}

// RegisterAll registers every terraform-mcp tool on s, each invoking the
// terraform-cli binary at bin.
func RegisterAll(s *mcp.Server, bin string) {
	registerRead(s, bin)
	registerGuarded(s, bin)
}
