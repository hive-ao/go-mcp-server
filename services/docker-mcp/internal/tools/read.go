// @author Seok Kyun. Choi.
// @since 2026-11-04
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// NoInput is the input for tools that take no arguments.
type NoInput struct{}

// PsInput is the input for the ps tool.
type PsInput struct {
	All     bool     `json:"all,omitempty" jsonschema:"include stopped containers"`
	Filters []string `json:"filters,omitempty" jsonschema:"docker filters, e.g. status=running or name=web"`
}

// ImagesInput is the input for the images tool.
type ImagesInput struct {
	Repository string   `json:"repository,omitempty" jsonschema:"only this repository[:tag]"`
	All        bool     `json:"all,omitempty" jsonschema:"include intermediate images"`
	Filters    []string `json:"filters,omitempty" jsonschema:"docker filters, e.g. dangling=true"`
}

// InspectInput is the input for the inspect tool.
type InspectInput struct {
	Names []string `json:"names" jsonschema:"container/image/volume/network names or IDs"`
	Type  string   `json:"type,omitempty" jsonschema:"narrow to one object type: container, image, volume, network, ..."`
}

// LogsInput is the input for the logs tool.
type LogsInput struct {
	Container  string `json:"container" jsonschema:"container name or ID"`
	Tail       int    `json:"tail,omitempty" jsonschema:"lines from the end (default 200)"`
	Since      string `json:"since,omitempty" jsonschema:"only logs after this time, e.g. 10m or 2026-11-04T10:00:00"`
	Until      string `json:"until,omitempty" jsonschema:"only logs before this time"`
	Timestamps bool   `json:"timestamps,omitempty" jsonschema:"prefix each line with its timestamp"`
}

// ContainersInput is the input for tools that take containers.
type ContainersInput struct {
	Containers []string `json:"containers" jsonschema:"container names or IDs"`
}

// StatsInput is the input for the stats tool.
type StatsInput struct {
	Containers []string `json:"containers,omitempty" jsonschema:"container names or IDs (default: all running)"`
}

// ContainerInput is the input for tools that take one container.
type ContainerInput struct {
	Container string `json:"container" jsonschema:"container name or ID"`
}

// PortInput is the input for the port tool.
type PortInput struct {
	Container string `json:"container" jsonschema:"container name or ID"`
	Port      string `json:"port,omitempty" jsonschema:"only this container port[/protocol], e.g. 80/tcp"`
}

// ImageInput is the input for tools that take one image.
type ImageInput struct {
	Image string `json:"image" jsonschema:"image name[:tag] or ID"`
}

// FiltersInput is the input for list tools that take only filters.
type FiltersInput struct {
	Filters []string `json:"filters,omitempty" jsonschema:"docker filters"`
}

func registerRead(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "ps",
		Description: "List containers (docker ps) as JSON objects with ID, Image, Status, Ports, Names",
	}, bin, func(in PsInput) (call, error) {
		return newArgs("ps").flag("all", in.All).strs("filter", in.Filters).done()
	})

	register(s, &mcp.Tool{
		Name:        "images",
		Description: "List local images (docker images)",
	}, bin, func(in ImagesInput) (call, error) {
		return newArgs("images").opt("repository", in.Repository).flag("all", in.All).strs("filter", in.Filters).done()
	})

	register(s, &mcp.Tool{
		Name:        "inspect",
		Description: "Low-level details of containers, images, volumes or networks (docker inspect, JSON array)",
	}, bin, func(in InspectInput) (call, error) {
		return newArgs("inspect").posList("names", in.Names, true).str("type", in.Type).done()
	})

	register(s, &mcp.Tool{
		Name:        "logs",
		Description: "Last lines of a container's logs (docker logs --tail, never follows); data is {stdout, stderr}",
	}, bin, func(in LogsInput) (call, error) {
		return newArgs("logs").pos("container", in.Container).num("tail", in.Tail).
			str("since", in.Since).str("until", in.Until).flag("timestamps", in.Timestamps).done()
	})

	register(s, &mcp.Tool{
		Name:        "stats",
		Description: "One snapshot of container resource usage (docker stats --no-stream)",
	}, bin, func(in StatsInput) (call, error) {
		return newArgs("stats").posList("containers", in.Containers, false).done()
	})

	register(s, &mcp.Tool{
		Name:        "version",
		Description: "Docker client and server versions (docker version)",
	}, bin, func(NoInput) (call, error) { return newArgs("version").done() })

	register(s, &mcp.Tool{
		Name:        "info",
		Description: "Docker system-wide information (docker info)",
	}, bin, func(NoInput) (call, error) { return newArgs("info").done() })

	register(s, &mcp.Tool{
		Name:        "top",
		Description: "Processes running in a container (docker top) as {titles, processes}",
	}, bin, func(in ContainerInput) (call, error) {
		return newArgs("top").pos("container", in.Container).done()
	})

	register(s, &mcp.Tool{
		Name:        "port",
		Description: "Port mappings of a container (docker port) as [{container_port, host_ip, host_port}]",
	}, bin, func(in PortInput) (call, error) {
		return newArgs("port").pos("container", in.Container).opt("port", in.Port).done()
	})

	register(s, &mcp.Tool{
		Name:        "diff",
		Description: "Filesystem changes in a container (docker diff) as [{kind A|C|D, path}]",
	}, bin, func(in ContainerInput) (call, error) {
		return newArgs("diff").pos("container", in.Container).done()
	})

	register(s, &mcp.Tool{
		Name:        "history",
		Description: "Layer history of an image (docker history)",
	}, bin, func(in ImageInput) (call, error) {
		return newArgs("history").pos("image", in.Image).done()
	})

	register(s, &mcp.Tool{
		Name:        "network_ls",
		Description: "List networks (docker network ls)",
	}, bin, func(in FiltersInput) (call, error) {
		return newArgs("network", "ls").strs("filter", in.Filters).done()
	})

	register(s, &mcp.Tool{
		Name:        "volume_ls",
		Description: "List volumes (docker volume ls)",
	}, bin, func(in FiltersInput) (call, error) {
		return newArgs("volume", "ls").strs("filter", in.Filters).done()
	})
}
