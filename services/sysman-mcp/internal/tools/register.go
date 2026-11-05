// @author Seok Kyun. Choi.
// @since 2026-11-05

// Package tools registers sysman-mcp's tools. Each calls the sysman binary
// (hive-ao/go-sysman) with --agent --json and returns its data.
package tools

import (
	"strconv"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// StatusInput is the input for service_status.
type StatusInput struct {
	Services []string `json:"services,omitempty" jsonschema:"systemd service names (\".service\" optional). Empty: the same list the sysman TUI monitors (config file, defaults, auto-detected)"`
	Cmdline  bool     `json:"cmdline,omitempty" jsonschema:"also return each main process's command line (may contain secrets; off by default)"`
	Config   string   `json:"config,omitempty" jsonschema:"sysman config file path (only used when services is empty)"`
}

// LogsInput is the input for service_logs.
type LogsInput struct {
	Service string `json:"service" jsonschema:"one systemd service name"`
	Lines   int    `json:"lines,omitempty" jsonschema:"how many recent journal lines to look at (1-1000, default 50)"`
	All     bool   `json:"all,omitempty" jsonschema:"return every recent line; by default, when the window has warning-or-worse lines, only those are returned (has_errors=true)"`
}

// ControlInput is the input for service_start/stop/restart.
type ControlInput struct {
	Services []string `json:"services" jsonschema:"one or more systemd service names on this host"`
}

// RegisterAll registers every sysman-mcp tool on server.
func RegisterAll(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "service_status",
		Description: "Status of systemd services on this host: active/sub/load state, PID, uptime, memory, CPU time, tasks, restart count, unit file. " +
			"A name systemd doesn't know fails with not_found",
	}, bin, func(in StatusInput) []string {
		args := append([]string{"status"}, in.Services...)
		if in.Cmdline {
			args = append(args, "--cmdline")
		}
		if in.Config != "" {
			args = append(args, "--config", in.Config)
		}
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "service_logs",
		Description: "Recent journalctl lines of one systemd service. Warnings and errors are surfaced first, as in the sysman TUI's Logs panel",
	}, bin, func(in LogsInput) []string {
		args := []string{"logs", in.Service}
		if in.Lines > 0 {
			args = append(args, "-n", strconv.Itoa(in.Lines))
		}
		if in.All {
			args = append(args, "--all")
		}
		return args
	})

	for _, c := range []struct{ action, what string }{
		{"start", "Start"},
		{"stop", "Stop"},
		{"restart", "Restart"},
	} {
		climcp.RegisterCLITool(s, &mcp.Tool{
			Name: "service_" + c.action,
			Description: c.what + " systemd services (sudo -n systemctl " + c.action + ", one by one). Nothing runs if any name is not on this host (not_found). " +
				"Needs passwordless sudo for systemctl; otherwise it fails at once with code permission — tell the person to run it or add a sudoers NOPASSWD rule. " +
				"Results per service in data.results; some failed → partial",
		}, bin, func(in ControlInput) []string {
			return append([]string{c.action}, in.Services...)
		})
	}
}
