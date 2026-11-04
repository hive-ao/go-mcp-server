// @author Seok Kyun. Choi.
// @since 2026-11-04
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// Irreversible docker operations call docker-cli like any other tool;
// docker-cli refuses them (code not_allowed) unless a person allowed the
// command path in ~/.config/hive-cli/allow.yaml. With --agent an allowed
// command runs without docker-cli's y/N prompt.

// RmInput is the input for the rm tool.
type RmInput struct {
	Containers []string `json:"containers" jsonschema:"container names or IDs"`
	Force      bool     `json:"force,omitempty" jsonschema:"remove even if running"`
}

// RmiInput is the input for the rmi tool.
type RmiInput struct {
	Images []string `json:"images" jsonschema:"image names or IDs"`
	Force  bool     `json:"force,omitempty" jsonschema:"remove even if containers use it"`
}

// KillInput is the input for the kill tool.
type KillInput struct {
	Containers []string `json:"containers" jsonschema:"container names or IDs"`
	Signal     string   `json:"signal,omitempty" jsonschema:"signal to send (default KILL)"`
}

// PushInput is the input for the push tool.
type PushInput struct {
	Image string `json:"image" jsonschema:"image[:tag] to push"`
}

// PruneInput is the input for prune tools without an "all" option.
type PruneInput struct {
	Filters []string `json:"filters,omitempty" jsonschema:"docker filters, e.g. until=24h"`
}

// PruneAllInput is the input for prune tools with an "all" option.
type PruneAllInput struct {
	All     bool     `json:"all,omitempty" jsonschema:"remove everything unused, not only dangling/anonymous"`
	Filters []string `json:"filters,omitempty" jsonschema:"docker filters, e.g. until=24h"`
}

// SystemPruneInput is the input for the system_prune tool.
type SystemPruneInput struct {
	All     bool     `json:"all,omitempty" jsonschema:"also remove unused tagged images"`
	Volumes bool     `json:"volumes,omitempty" jsonschema:"also remove unused volumes"`
	Filters []string `json:"filters,omitempty" jsonschema:"docker filters, e.g. until=24h"`
}

// NamesInput is the input for volume_rm and network_rm.
type NamesInput struct {
	Names []string `json:"names" jsonschema:"names to remove"`
}

func registerGuarded(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "rm",
		Description: "Remove containers and their changed files (docker rm, irreversible)" + closedNote,
	}, bin, func(in RmInput) (call, error) {
		return newArgs("rm").posList("containers", in.Containers, true).flag("force", in.Force).done()
	})

	register(s, &mcp.Tool{
		Name:        "rmi",
		Description: "Remove local images (docker rmi, irreversible)" + closedNote,
	}, bin, func(in RmiInput) (call, error) {
		return newArgs("rmi").posList("images", in.Images, true).flag("force", in.Force).done()
	})

	register(s, &mcp.Tool{
		Name:        "kill",
		Description: "Kill containers without a clean shutdown (docker kill)" + closedNote,
	}, bin, func(in KillInput) (call, error) {
		return newArgs("kill").posList("containers", in.Containers, true).str("signal", in.Signal).done()
	})

	register(s, &mcp.Tool{
		Name:        "push",
		Description: "Push an image to its registry, overwriting the remote tag (docker push --quiet)" + closedNote,
	}, bin, func(in PushInput) (call, error) {
		return newArgs("push").pos("image", in.Image).done()
	})

	register(s, &mcp.Tool{
		Name:        "system_prune",
		Description: "Remove stopped containers, unused networks, dangling images and build cache at once (docker system prune, irreversible)" + closedNote,
	}, bin, func(in SystemPruneInput) (call, error) {
		return newArgs("system", "prune").flag("all", in.All).flag("volumes", in.Volumes).strs("filter", in.Filters).done()
	})

	for _, p := range []struct{ group, what string }{
		{"image", "unused images"},
		{"volume", "unused volumes and their data"},
		{"builder", "build cache"},
	} {
		register(s, &mcp.Tool{
			Name:        p.group + "_prune",
			Description: "Remove " + p.what + " (docker " + p.group + " prune, irreversible)" + closedNote,
		}, bin, func(in PruneAllInput) (call, error) {
			return newArgs(p.group, "prune").flag("all", in.All).strs("filter", in.Filters).done()
		})
	}

	for _, p := range []struct{ group, what string }{
		{"container", "all stopped containers"},
		{"network", "unused networks"},
	} {
		register(s, &mcp.Tool{
			Name:        p.group + "_prune",
			Description: "Remove " + p.what + " (docker " + p.group + " prune, irreversible)" + closedNote,
		}, bin, func(in PruneInput) (call, error) {
			return newArgs(p.group, "prune").strs("filter", in.Filters).done()
		})
	}

	for _, group := range []string{"volume", "network"} {
		register(s, &mcp.Tool{
			Name:        group + "_rm",
			Description: "Remove " + group + "s (docker " + group + " rm, irreversible)" + closedNote,
		}, bin, func(in NamesInput) (call, error) {
			return newArgs(group, "rm").posList("names", in.Names, true).done()
		})
	}

	register(s, &mcp.Tool{
		Name:        "compose_rm",
		Description: "Remove a compose project's stopped service containers (docker compose rm, irreversible)" + closedNote,
	}, bin, func(in ComposeRmInput) (call, error) {
		return in.compose("rm").flag("stop", in.Stop).posList("services", in.Services, false).done()
	})
}
