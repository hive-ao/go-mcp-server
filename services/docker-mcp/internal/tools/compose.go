// @author Seok Kyun. Choi.
// @since 2026-11-04
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// ComposeProject selects a compose project; every compose tool embeds it.
type ComposeProject struct {
	Files            []string `json:"files,omitempty" jsonschema:"compose files (default: compose.yaml etc. in project_directory or the server's working directory)"`
	ProjectDirectory string   `json:"project_directory,omitempty" jsonschema:"project directory on this machine"`
	ProjectName      string   `json:"project_name,omitempty" jsonschema:"project name"`
}

// compose starts a "compose <sub>" argument list with the project flags.
func (p ComposeProject) compose(sub string) *args {
	return newArgs("compose", sub).strs("file", p.Files).
		str("project-directory", p.ProjectDirectory).str("project-name", p.ProjectName)
}

// ComposeConfigInput is the input for the compose_config tool.
type ComposeConfigInput struct {
	ComposeProject
}

// ComposePsInput is the input for the compose_ps tool.
type ComposePsInput struct {
	ComposeProject
	Services []string `json:"services,omitempty" jsonschema:"only these services"`
	All      bool     `json:"all,omitempty" jsonschema:"include stopped containers"`
}

// ComposeUpInput is the input for the compose_up tool.
type ComposeUpInput struct {
	ComposeProject
	Services []string `json:"services,omitempty" jsonschema:"only these services (default: all)"`
	Detach   bool     `json:"detach,omitempty" jsonschema:"start in the background; without it the call waits until the containers exit"`
	Build    bool     `json:"build,omitempty" jsonschema:"build images before starting"`
	Wait     bool     `json:"wait,omitempty" jsonschema:"wait until services are running/healthy (with detach)"`
}

// ComposeDownInput is the input for the compose_down tool.
type ComposeDownInput struct {
	ComposeProject
	Volumes bool `json:"volumes,omitempty" jsonschema:"also remove the project's volumes and their data — closed by default, runs only if a person allowed \"compose down --volumes\" in ~/.config/hive-cli/allow.yaml"`
}

// ComposeRmInput is the input for the compose_rm tool.
type ComposeRmInput struct {
	ComposeProject
	Services []string `json:"services,omitempty" jsonschema:"only these services (default: all stopped)"`
	Stop     bool     `json:"stop,omitempty" jsonschema:"stop the containers first"`
}

func registerCompose(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "compose_ps",
		Description: "List a compose project's containers (docker compose ps)",
	}, bin, func(in ComposePsInput) (call, error) {
		return in.compose("ps").flag("all", in.All).posList("services", in.Services, false).done()
	})

	register(s, &mcp.Tool{
		Name:        "compose_config",
		Description: "The merged, resolved compose configuration as JSON (docker compose config)",
	}, bin, func(in ComposeConfigInput) (call, error) {
		return in.compose("config").done()
	})

	register(s, &mcp.Tool{
		Name:        "compose_up",
		Description: "Create and start a compose project's services (docker compose up)",
	}, bin, func(in ComposeUpInput) (call, error) {
		return in.compose("up").flag("detach", in.Detach).flag("build", in.Build).flag("wait", in.Wait).
			posList("services", in.Services, false).done()
	})

	register(s, &mcp.Tool{
		Name: "compose_down",
		Description: "Stop and remove a compose project's containers and networks (docker compose down; compose_up brings them back). " +
			"With volumes=true it also deletes the volumes" + closedNote,
	}, bin, func(in ComposeDownInput) (call, error) {
		return in.compose("down").flag("volumes", in.Volumes).done()
	})
}
