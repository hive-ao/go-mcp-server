// @author Seok Kyun. Choi.
// @since 2026-11-05

// Package tools registers sshman-mcp's tools. Each calls the sshman binary
// (hive-ao/go-sshman) in --agent mode; sshman decides what runs.
package tools

import (
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Target names one tunnel or host: Env (optional, empty = entries without an
// environment) plus Name.
type Target struct {
	Name string `json:"name" jsonschema:"entry name"`
	Env  string `json:"env,omitempty" jsonschema:"environment the entry belongs to (empty = entries without one)"`
}

// ListInput is the input for tunnel_list and host_list.
type ListInput struct {
	Env string `json:"env,omitempty" jsonschema:"only this environment"`
}

// StopInput is the input for tunnel_stop.
type StopInput struct {
	Name string `json:"name,omitempty" jsonschema:"tunnel name (omit with all=true)"`
	Env  string `json:"env,omitempty" jsonschema:"environment"`
	All  bool   `json:"all,omitempty" jsonschema:"stop every tunnel"`
}

// TunnelWriteInput is the input for tunnel_add and tunnel_edit.
type TunnelWriteInput struct {
	Name    string   `json:"name" jsonschema:"entry name"`
	Env     string   `json:"env,omitempty" jsonschema:"environment (tunnel_edit: used to find the entry)"`
	NewEnv  string   `json:"new_env,omitempty" jsonschema:"tunnel_edit only: new environment"`
	NewName string   `json:"new_name,omitempty" jsonschema:"tunnel_edit only: new name"`
	Command string   `json:"command,omitempty" jsonschema:"program to run (default ssh). tunnel_start later runs it as is"`
	SSHArgs []string `json:"ssh_args,omitempty" jsonschema:"arguments for the program, e.g. [\"-N\",\"-L\",\"18200:10.0.2.67:18200\",\"-p\",\"40022\",\"user@host\"]. Required for tunnel_add"`
}

// HostWriteInput is the input for host_add and host_edit.
type HostWriteInput struct {
	Name         string `json:"name" jsonschema:"entry name"`
	Env          string `json:"env,omitempty" jsonschema:"environment (host_edit: used to find the entry)"`
	NewEnv       string `json:"new_env,omitempty" jsonschema:"host_edit only: new environment"`
	NewName      string `json:"new_name,omitempty" jsonschema:"host_edit only: new name"`
	HostName     string `json:"hostname,omitempty" jsonschema:"host to connect to (required for host_add)"`
	User         string `json:"user,omitempty" jsonschema:"SSH user"`
	Port         string `json:"port,omitempty" jsonschema:"SSH port (default 22)"`
	ProxyJump    string `json:"proxy_jump,omitempty" jsonschema:"ProxyJump alias"`
	IdentityFile string `json:"identity_file,omitempty" jsonschema:"path of the private key"`
}

const closedNote = "Closed by default in agent mode — runs only if a person listed it under sshman in ~/.config/hive-cli/allow.yaml " +
	"(code not_allowed with a human_command to relay otherwise; never edit that file yourself)"

// checkName rejects names sshman would read as a flag.
func checkName(label, v string, required bool) error {
	if v == "" && required {
		return fmt.Errorf("%s가 필요합니다", label)
	}
	if strings.HasPrefix(v, "-") {
		return fmt.Errorf("%s는 '-'로 시작할 수 없습니다: %q", label, v)
	}
	return nil
}

func withEnv(args []string, env string) []string {
	if env != "" {
		args = append(args, "--env", env)
	}
	return args
}

// RegisterAll registers every sshman-mcp tool on server.
func RegisterAll(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "tunnel_list",
		Description: "List SSH tunnels with their command and whether each is Running (judged by the ssh control socket). Read-only",
	}, bin, func(in ListInput) ([]string, error) {
		return withEnv([]string{"tunnel", "list"}, in.Env), nil
	})

	register(s, &mcp.Tool{
		Name: "tunnel_start",
		Description: "Start a port-forwarding (-N) tunnel in the background; the saved entry's command runs as the person defined it. " +
			"An interactive tunnel (no -N) is always refused — it needs a terminal (code refused, human_command to relay)",
	}, bin, func(in Target) ([]string, error) {
		if err := checkName("name", in.Name, true); err != nil {
			return nil, err
		}
		return withEnv([]string{"tunnel", "start", in.Name}, in.Env), nil
	})

	register(s, &mcp.Tool{
		Name:        "tunnel_stop",
		Description: "Stop one tunnel, or all of them with all=true",
	}, bin, func(in StopInput) ([]string, error) {
		if !in.All && in.Name == "" {
			return nil, errors.New("name 또는 all=true가 필요합니다")
		}
		if err := checkName("name", in.Name, false); err != nil {
			return nil, err
		}
		args := []string{"tunnel", "stop"}
		if in.All {
			args = append(args, "--all")
		} else {
			args = append(args, in.Name)
		}
		return withEnv(args, in.Env), nil
	})

	register(s, &mcp.Tool{
		Name:        "tunnel_open",
		Description: "Open a running port-forwarding tunnel's http://localhost:<port> in the person's default browser",
	}, bin, func(in Target) ([]string, error) {
		if err := checkName("name", in.Name, true); err != nil {
			return nil, err
		}
		return withEnv([]string{"tunnel", "open", in.Name}, in.Env), nil
	})

	register(s, &mcp.Tool{
		Name:        "host_list",
		Description: "List SSH hosts (alias, hostname, user, port, proxy jump, identity file). Passwords are never returned. Read-only",
	}, bin, func(in ListInput) ([]string, error) {
		return withEnv([]string{"host", "list"}, in.Env), nil
	})

	register(s, &mcp.Tool{
		Name: "host_connect",
		Description: "Always refused: an SSH session needs a terminal. Returns code refused with the command (human_command) " +
			"a person runs in their own terminal",
	}, bin, func(in Target) ([]string, error) {
		if err := checkName("name", in.Name, true); err != nil {
			return nil, err
		}
		return withEnv([]string{"host", "connect", in.Name}, in.Env), nil
	})

	register(s, &mcp.Tool{
		Name: "tunnel_add",
		Description: "Add a tunnel entry. A tunnel entry holds the command that tunnel_start later runs, so writing one is arbitrary command execution. " +
			closedNote,
	}, bin, func(in TunnelWriteInput) ([]string, error) {
		if err := checkName("name", in.Name, true); err != nil {
			return nil, err
		}
		if len(in.SSHArgs) == 0 {
			return nil, errors.New("ssh_args가 필요합니다")
		}
		args := withEnv([]string{"tunnel", "add", in.Name}, in.Env)
		if in.Command != "" {
			args = append(args, "--command", in.Command)
		}
		return append(append(args, "--"), in.SSHArgs...), nil
	})

	register(s, &mcp.Tool{
		Name:        "tunnel_edit",
		Description: "Edit a tunnel entry (fields you omit are kept). Changing its command or arguments changes what tunnel_start runs. " + closedNote,
	}, bin, func(in TunnelWriteInput) ([]string, error) {
		for _, c := range []struct{ l, v string }{{"name", in.Name}, {"new_name", in.NewName}, {"new_env", in.NewEnv}} {
			if err := checkName(c.l, c.v, c.l == "name"); err != nil {
				return nil, err
			}
		}
		args := withEnv([]string{"tunnel", "edit", in.Name}, in.Env)
		if in.NewEnv != "" {
			args = append(args, "--new-env", in.NewEnv)
		}
		if in.NewName != "" {
			args = append(args, "--new-name", in.NewName)
		}
		if in.Command != "" {
			args = append(args, "--command", in.Command)
		}
		if len(in.SSHArgs) > 0 {
			args = append(append(args, "--"), in.SSHArgs...)
		}
		return args, nil
	})

	register(s, &mcp.Tool{
		Name:        "tunnel_rm",
		Description: "Delete a tunnel entry and its stored password (irreversible). " + closedNote,
	}, bin, func(in Target) ([]string, error) {
		if err := checkName("name", in.Name, true); err != nil {
			return nil, err
		}
		return withEnv([]string{"tunnel", "rm", in.Name}, in.Env), nil
	})

	register(s, &mcp.Tool{
		Name:        "host_add",
		Description: "Add an SSH host entry (exported to ~/.ssh/config). Passwords can't be set here. " + closedNote,
	}, bin, func(in HostWriteInput) ([]string, error) {
		if err := checkName("name", in.Name, true); err != nil {
			return nil, err
		}
		if in.HostName == "" {
			return nil, errors.New("hostname이 필요합니다")
		}
		return hostFlags(withEnv([]string{"host", "add", in.Name}, in.Env), in), nil
	})

	register(s, &mcp.Tool{
		Name:        "host_edit",
		Description: "Edit an SSH host entry (fields you omit are kept). " + closedNote,
	}, bin, func(in HostWriteInput) ([]string, error) {
		for _, c := range []struct{ l, v string }{{"name", in.Name}, {"new_name", in.NewName}, {"new_env", in.NewEnv}} {
			if err := checkName(c.l, c.v, c.l == "name"); err != nil {
				return nil, err
			}
		}
		args := withEnv([]string{"host", "edit", in.Name}, in.Env)
		if in.NewEnv != "" {
			args = append(args, "--new-env", in.NewEnv)
		}
		if in.NewName != "" {
			args = append(args, "--new-name", in.NewName)
		}
		return hostFlags(args, in), nil
	})

	register(s, &mcp.Tool{
		Name:        "host_rm",
		Description: "Delete an SSH host entry and its stored password (irreversible). " + closedNote,
	}, bin, func(in Target) ([]string, error) {
		if err := checkName("name", in.Name, true); err != nil {
			return nil, err
		}
		return withEnv([]string{"host", "rm", in.Name}, in.Env), nil
	})

	register(s, &mcp.Tool{
		Name:        "config_export_ssh",
		Description: "Rewrite ~/.ssh/config from the host list. " + closedNote,
	}, bin, func(struct{}) ([]string, error) {
		return []string{"config", "export-ssh"}, nil
	})
}

func hostFlags(args []string, in HostWriteInput) []string {
	for _, f := range []struct{ flag, v string }{
		{"--hostname", in.HostName}, {"--user", in.User}, {"--port", in.Port},
		{"--proxy-jump", in.ProxyJump}, {"--identity-file", in.IdentityFile},
	} {
		if f.v != "" {
			args = append(args, f.flag, f.v)
		}
	}
	return args
}
