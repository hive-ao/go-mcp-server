// @author Seok Kyun. Choi.
// @since 2026-11-04
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// DirOnlyInput is the input for tools that take only dir.
type DirOnlyInput struct {
	DirInput
}

// InitInput is the input for the init tool.
type InitInput struct {
	DirInput
	BackendConfig []string `json:"backend_config,omitempty" jsonschema:"backend config files or key=value"`
	Upgrade       bool     `json:"upgrade,omitempty" jsonschema:"upgrade providers and modules within their constraints"`
	Reconfigure   bool     `json:"reconfigure,omitempty" jsonschema:"ignore the saved backend configuration (does not migrate state)"`
}

// FmtInput is the input for the fmt tool.
type FmtInput struct {
	DirInput
	Paths     []string `json:"paths,omitempty" jsonschema:"files or directories to check (default: dir)"`
	Write     bool     `json:"write,omitempty" jsonschema:"rewrite files that are not formatted (default: check only, an unformatted file is an error with the diff)"`
	Recursive bool     `json:"recursive,omitempty" jsonschema:"include subdirectories"`
}

// PlanInput is the input for the plan tool.
type PlanInput struct {
	DirInput
	VarsInput
	Out         string   `json:"out,omitempty" jsonschema:"save the plan to this file (relative to dir) for a later apply"`
	Targets     []string `json:"targets,omitempty" jsonschema:"only these resource addresses"`
	Replace     []string `json:"replace,omitempty" jsonschema:"plan to destroy and recreate these resource addresses"`
	RefreshOnly bool     `json:"refresh_only,omitempty" jsonschema:"only the drift between real infrastructure and state"`
	Destroy     bool     `json:"destroy,omitempty" jsonschema:"plan destroying everything (a plan only, changes nothing)"`
}

// ShowInput is the input for the show tool.
type ShowInput struct {
	DirInput
	File string `json:"file,omitempty" jsonschema:"saved plan or state file (default: current state)"`
}

// OutputInput is the input for the output tool.
type OutputInput struct {
	DirInput
	Name string `json:"name,omitempty" jsonschema:"only this output (default: all)"`
}

// StateListInput is the input for the state_list tool.
type StateListInput struct {
	DirInput
	Addresses []string `json:"addresses,omitempty" jsonschema:"only resources matching these addresses"`
	ID        string   `json:"id,omitempty" jsonschema:"only the resource with this id"`
}

// AddressInput is the input for tools that take one resource address.
type AddressInput struct {
	DirInput
	Address string `json:"address" jsonschema:"resource address, e.g. aws_s3_bucket.logs"`
}

// GraphInput is the input for the graph tool.
type GraphInput struct {
	DirInput
	Type string `json:"type,omitempty" jsonschema:"graph type: plan, plan-refresh-only, plan-destroy or apply"`
	Plan string `json:"plan,omitempty" jsonschema:"graph of this saved plan file (relative to dir)"`
}

// WorkspaceInput is the input for workspace tools that take a name.
type WorkspaceInput struct {
	DirInput
	Name string `json:"name" jsonschema:"workspace name"`
}

func registerRead(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "version",
		Description: "Terraform version and selected provider versions (terraform version -json)",
	}, bin, func(in DirOnlyInput) ([]string, error) { return in.cmd("version").done() })

	register(s, &mcp.Tool{
		Name:        "init",
		Description: "Initialize a working directory: backend, providers, modules (terraform init); data.output is terraform's text",
	}, bin, func(in InitInput) ([]string, error) {
		return in.cmd("init").strs("backend-config", in.BackendConfig).flag("upgrade", in.Upgrade).
			flag("reconfigure", in.Reconfigure).done()
	})

	register(s, &mcp.Tool{
		Name:        "validate",
		Description: "Validate the configuration (terraform validate) as {valid, error_count, warning_count, diagnostics}; errors come back as a tool error with diagnostics",
	}, bin, func(in DirOnlyInput) ([]string, error) { return in.cmd("validate").done() })

	register(s, &mcp.Tool{
		Name:        "fmt",
		Description: "Check formatting (terraform fmt -check -diff); write=true rewrites the files instead",
	}, bin, func(in FmtInput) ([]string, error) {
		return in.cmd("fmt").flag("write", in.Write).flag("recursive", in.Recursive).
			posList("paths", in.Paths, false).done()
	})

	register(s, &mcp.Tool{
		Name: "plan",
		Description: "Plan changes without making them (terraform plan): counts to add/change/destroy, per-resource actions, diagnostics, has_changes. " +
			"Save with out to apply exactly this plan later",
	}, bin, func(in PlanInput) ([]string, error) {
		a := in.cmd("plan").str("out", in.Out)
		return in.VarsInput.add(a).strs("target", in.Targets).strs("replace", in.Replace).
			flag("refresh-only", in.RefreshOnly).flag("destroy", in.Destroy).done()
	})

	register(s, &mcp.Tool{
		Name:        "show",
		Description: "Current state or a saved plan as terraform show -json (sensitive values masked)",
	}, bin, func(in ShowInput) ([]string, error) {
		return in.cmd("show").opt("file", in.File).done()
	})

	register(s, &mcp.Tool{
		Name:        "output",
		Description: "Root module outputs as [{name, sensitive, type, value}] (sensitive values masked)",
	}, bin, func(in OutputInput) ([]string, error) {
		return in.cmd("output").opt("name", in.Name).done()
	})

	register(s, &mcp.Tool{
		Name:        "state_list",
		Description: "Resource addresses in the state (terraform state list)",
	}, bin, func(in StateListInput) ([]string, error) {
		return in.cmd("state", "list").str("id", in.ID).posList("addresses", in.Addresses, false).done()
	})

	register(s, &mcp.Tool{
		Name:        "state_show",
		Description: "One resource from the state (sensitive values masked)",
	}, bin, func(in AddressInput) ([]string, error) {
		return in.cmd("state", "show").pos("address", in.Address).done()
	})

	register(s, &mcp.Tool{
		Name:        "providers",
		Description: "Provider requirement tree of the configuration and state (terraform providers)",
	}, bin, func(in DirOnlyInput) ([]string, error) { return in.cmd("providers").done() })

	register(s, &mcp.Tool{
		Name:        "graph",
		Description: "Dependency graph in DOT format (terraform graph)",
	}, bin, func(in GraphInput) ([]string, error) {
		return in.cmd("graph").str("type", in.Type).str("plan", in.Plan).done()
	})

	register(s, &mcp.Tool{
		Name:        "workspace_list",
		Description: "Workspaces as [{name, current}]",
	}, bin, func(in DirOnlyInput) ([]string, error) { return in.cmd("workspace", "list").done() })

	register(s, &mcp.Tool{
		Name:        "workspace_show",
		Description: "Current workspace name",
	}, bin, func(in DirOnlyInput) ([]string, error) { return in.cmd("workspace", "show").done() })

	register(s, &mcp.Tool{
		Name:        "workspace_new",
		Description: "Create a workspace and switch to it (terraform workspace new)",
	}, bin, func(in WorkspaceInput) ([]string, error) {
		return in.cmd("workspace", "new").pos("name", in.Name).done()
	})

	register(s, &mcp.Tool{
		Name:        "workspace_select",
		Description: "Switch to a workspace (terraform workspace select)",
	}, bin, func(in WorkspaceInput) ([]string, error) {
		return in.cmd("workspace", "select").pos("name", in.Name).done()
	})

	register(s, &mcp.Tool{
		Name:        "untaint",
		Description: "Remove a resource's taint mark, cancelling its planned recreation (terraform untaint)",
	}, bin, func(in AddressInput) ([]string, error) {
		return in.cmd("untaint").pos("address", in.Address).done()
	})
}
