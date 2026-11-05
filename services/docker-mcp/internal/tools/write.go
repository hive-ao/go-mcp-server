// @author Seok Kyun. Choi.
// @since 2026-11-04
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// PullInput is the input for the pull tool.
type PullInput struct {
	Image    string `json:"image" jsonschema:"image[:tag|@digest]"`
	Platform string `json:"platform,omitempty" jsonschema:"platform, e.g. linux/amd64"`
}

// BuildInput is the input for the build tool.
type BuildInput struct {
	Path      string   `json:"path" jsonschema:"build context directory on this machine"`
	Tags      []string `json:"tags,omitempty" jsonschema:"image name:tag to give the result"`
	File      string   `json:"file,omitempty" jsonschema:"Dockerfile path"`
	BuildArgs []string `json:"build_args,omitempty" jsonschema:"build arguments KEY=VALUE"`
	NoCache   bool     `json:"no_cache,omitempty" jsonschema:"do not use the build cache"`
	Platform  string   `json:"platform,omitempty" jsonschema:"platform, e.g. linux/amd64"`
	Pull      bool     `json:"pull,omitempty" jsonschema:"always pull newer base images"`
	Target    string   `json:"target,omitempty" jsonschema:"build stage to stop at"`
}

// RunInput is the input for the run tool.
type RunInput struct {
	Image    string   `json:"image" jsonschema:"image to run"`
	Command  []string `json:"command,omitempty" jsonschema:"container command and its arguments, one element each (default: the image's CMD)"`
	Detach   bool     `json:"detach,omitempty" jsonschema:"run in the background and return the container ID; without it the call waits until the container exits"`
	Name     string   `json:"name,omitempty" jsonschema:"container name"`
	Env      []string `json:"env,omitempty" jsonschema:"environment variables KEY=VALUE"`
	Publish  []string `json:"publish,omitempty" jsonschema:"port mappings host:container"`
	Volumes  []string `json:"volumes,omitempty" jsonschema:"volume or bind mounts source:target[:options]"`
	Network  string   `json:"network,omitempty" jsonschema:"network to attach"`
	Workdir  string   `json:"workdir,omitempty" jsonschema:"working directory inside the container"`
	Platform string   `json:"platform,omitempty" jsonschema:"platform, e.g. linux/amd64"`
	Rm       bool     `json:"rm,omitempty" jsonschema:"remove the container when it exits"`
}

// ExecInput is the input for the exec tool.
type ExecInput struct {
	Container string   `json:"container" jsonschema:"running container name or ID"`
	Command   []string `json:"command" jsonschema:"command and its arguments, one element each, e.g. [\"ls\",\"-la\",\"/app\"]"`
	Env       []string `json:"env,omitempty" jsonschema:"environment variables KEY=VALUE"`
	User      string   `json:"user,omitempty" jsonschema:"user to run as"`
	Workdir   string   `json:"workdir,omitempty" jsonschema:"working directory inside the container"`
}

// TagInput is the input for the tag tool.
type TagInput struct {
	Source string `json:"source" jsonschema:"existing image"`
	Target string `json:"target" jsonschema:"new name[:tag]"`
}

// CpInput is the input for the cp tool.
type CpInput struct {
	Source      string `json:"source" jsonschema:"source path; container:path for a container side"`
	Destination string `json:"destination" jsonschema:"destination path; container:path for a container side"`
}

// CreateInput is the input for network_create and volume_create.
type CreateInput struct {
	Name   string   `json:"name" jsonschema:"name to create"`
	Driver string   `json:"driver,omitempty" jsonschema:"driver"`
	Labels []string `json:"labels,omitempty" jsonschema:"labels KEY=VALUE"`
}

func registerWrite(s *mcp.Server, bin string) {
	for _, name := range []string{"start", "stop", "restart"} {
		register(s, &mcp.Tool{
			Name:        name,
			Description: "docker " + name + " the given containers",
		}, bin, func(in ContainersInput) (call, error) {
			return newArgs(name).posList("containers", in.Containers, true).done()
		})
	}

	register(s, &mcp.Tool{
		Name:        "pull",
		Description: "Pull an image (docker pull --quiet); data.stdout is the pulled image name",
	}, bin, func(in PullInput) (call, error) {
		return newArgs("pull").pos("image", in.Image).str("platform", in.Platform).done()
	})

	register(s, &mcp.Tool{
		Name:        "build",
		Description: "Build an image from a local context (docker build --quiet); data.stdout is the image ID",
	}, bin, func(in BuildInput) (call, error) {
		return newArgs("build").pos("path", in.Path).strs("tag", in.Tags).str("file", in.File).
			strs("build-arg", in.BuildArgs).flag("no-cache", in.NoCache).str("platform", in.Platform).
			flag("pull", in.Pull).str("target", in.Target).done()
	})

	register(s, &mcp.Tool{
		Name: "run",
		Description: "Create and start a container (docker run, no TTY/stdin). Without detach it waits for the container to exit " +
			"and returns its {stdout, stderr}; with detach it returns the container ID",
	}, bin, func(in RunInput) (call, error) {
		return newArgs("run").pos("image", in.Image).flag("detach", in.Detach).str("name", in.Name).
			strs("env", in.Env).strs("publish", in.Publish).strs("volume", in.Volumes).str("network", in.Network).
			str("workdir", in.Workdir).str("platform", in.Platform).flag("rm", in.Rm).
			withCommand(in.Command, false)
	})

	register(s, &mcp.Tool{
		Name:        "exec",
		Description: "Run a command in a running container (docker exec, no TTY/stdin) and return its {stdout, stderr}",
	}, bin, func(in ExecInput) (call, error) {
		return newArgs("exec").pos("container", in.Container).strs("env", in.Env).str("user", in.User).
			str("workdir", in.Workdir).withCommand(in.Command, true)
	})

	register(s, &mcp.Tool{
		Name:        "tag",
		Description: "Give an image another name (docker tag)",
	}, bin, func(in TagInput) (call, error) {
		return newArgs("tag").pos("source", in.Source).pos("target", in.Target).done()
	})

	register(s, &mcp.Tool{
		Name:        "cp",
		Description: "Copy files between a container and this machine (docker cp; one side is container:path)",
	}, bin, func(in CpInput) (call, error) {
		return newArgs("cp").pos("source", in.Source).pos("destination", in.Destination).done()
	})

	for _, group := range []string{"network", "volume"} {
		register(s, &mcp.Tool{
			Name:        group + "_create",
			Description: "Create a " + group + " (docker " + group + " create)",
		}, bin, func(in CreateInput) (call, error) {
			return newArgs(group, "create").pos("name", in.Name).str("driver", in.Driver).strs("label", in.Labels).done()
		})
	}
}
