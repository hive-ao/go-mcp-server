// @author Seok Kyun. Choi.
// @since 2026-11-04
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// Irreversible terraform operations call terraform-cli like any other tool;
// terraform-cli refuses them (code not_allowed) before running terraform
// unless a person allowed the command path in ~/.config/hive-cli/allow.yaml.
// terraform-cli never uses -auto-approve for apply/destroy: it saves a plan
// and applies exactly that plan, and with --agent skips its own y/N prompt.

// ApplyInput is the input for the apply tool.
type ApplyInput struct {
	DirInput
	VarsInput
	PlanFile    string   `json:"plan_file,omitempty" jsonschema:"saved plan file (relative to dir) to apply exactly; omit to plan and apply that plan (vars/targets/replace/refresh_only apply only then)"`
	Targets     []string `json:"targets,omitempty" jsonschema:"only these resource addresses"`
	Replace     []string `json:"replace,omitempty" jsonschema:"destroy and recreate these resource addresses"`
	RefreshOnly bool     `json:"refresh_only,omitempty" jsonschema:"only write the drift between real infrastructure and state into the state"`
}

// DestroyInput is the input for the destroy tool.
type DestroyInput struct {
	DirInput
	VarsInput
	Targets []string `json:"targets,omitempty" jsonschema:"only these resource addresses"`
}

// ImportInput is the input for the import tool.
type ImportInput struct {
	DirInput
	VarsInput
	Address string `json:"address" jsonschema:"resource address to import into"`
	ID      string `json:"id" jsonschema:"provider-specific id of the existing object"`
}

// StateRmInput is the input for the state_rm tool.
type StateRmInput struct {
	DirInput
	Addresses []string `json:"addresses" jsonschema:"resource addresses to forget"`
	DryRun    bool     `json:"dry_run,omitempty" jsonschema:"only show what would be removed (open, not guarded)"`
}

// StateMvInput is the input for the state_mv tool.
type StateMvInput struct {
	DirInput
	Source      string `json:"source" jsonschema:"current resource address"`
	Destination string `json:"destination" jsonschema:"new resource address"`
	DryRun      bool   `json:"dry_run,omitempty" jsonschema:"only show what would move (open, not guarded)"`
}

// StatePushInput is the input for the state_push tool.
type StatePushInput struct {
	DirInput
	File  string `json:"file" jsonschema:"local state file to upload (relative to dir)"`
	Force bool   `json:"force,omitempty" jsonschema:"skip lineage/serial checks — needs its own allow-list entry \"state push --force\""`
}

// ReplaceProviderInput is the input for the state_replace_provider tool.
type ReplaceProviderInput struct {
	DirInput
	From string `json:"from" jsonschema:"current provider address, e.g. registry.terraform.io/hashicorp/aws"`
	To   string `json:"to" jsonschema:"new provider address"`
}

// ForceUnlockInput is the input for the force_unlock tool.
type ForceUnlockInput struct {
	DirInput
	LockID string `json:"lock_id" jsonschema:"lock ID from the lock error"`
}

// WorkspaceDeleteInput is the input for the workspace_delete tool.
type WorkspaceDeleteInput struct {
	DirInput
	Name  string `json:"name" jsonschema:"workspace name"`
	Force bool   `json:"force,omitempty" jsonschema:"delete even if it still manages resources — needs its own allow-list entry \"workspace delete --force\""`
}

func registerGuarded(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name: "apply",
		Description: "Apply changes (terraform apply): a saved plan_file exactly, or else a fresh plan that is applied as planned; " +
			"returns the plan summary and applied resources" + closedNote,
	}, bin, func(in ApplyInput) ([]string, error) {
		a := in.cmd("apply").opt("plan_file", in.PlanFile)
		return in.VarsInput.add(a).strs("target", in.Targets).strs("replace", in.Replace).
			flag("refresh-only", in.RefreshOnly).done()
	})

	register(s, &mcp.Tool{
		Name:        "destroy",
		Description: "Destroy all managed infrastructure (terraform destroy, via a saved destroy plan). To only see the plan use plan with destroy=true" + closedNote,
	}, bin, func(in DestroyInput) ([]string, error) {
		return in.VarsInput.add(in.cmd("destroy")).strs("target", in.Targets).done()
	})

	register(s, &mcp.Tool{
		Name:        "import",
		Description: "Import an existing object into the state (terraform import)" + closedNote,
	}, bin, func(in ImportInput) ([]string, error) {
		a := in.cmd("import").pos("address", in.Address).pos("id", in.ID)
		return in.VarsInput.add(a).done()
	})

	register(s, &mcp.Tool{
		Name:        "state_rm",
		Description: "Make terraform forget resources without destroying them (terraform state rm); dry_run=true is open" + closedNote,
	}, bin, func(in StateRmInput) ([]string, error) {
		return in.cmd("state", "rm").flag("dry-run", in.DryRun).posList("addresses", in.Addresses, true).done()
	})

	register(s, &mcp.Tool{
		Name:        "state_mv",
		Description: "Move a resource to another address in the state (terraform state mv); dry_run=true is open" + closedNote,
	}, bin, func(in StateMvInput) ([]string, error) {
		return in.cmd("state", "mv").flag("dry-run", in.DryRun).pos("source", in.Source).
			pos("destination", in.Destination).done()
	})

	register(s, &mcp.Tool{
		Name:        "state_push",
		Description: "Overwrite the remote state with a local file (terraform state push)" + closedNote,
	}, bin, func(in StatePushInput) ([]string, error) {
		return in.cmd("state", "push").flag("force", in.Force).pos("file", in.File).done()
	})

	register(s, &mcp.Tool{
		Name:        "state_replace_provider",
		Description: "Replace a provider address in the state (terraform state replace-provider)" + closedNote,
	}, bin, func(in ReplaceProviderInput) ([]string, error) {
		return in.cmd("state", "replace-provider").pos("from", in.From).pos("to", in.To).done()
	})

	register(s, &mcp.Tool{
		Name:        "taint",
		Description: "Mark a resource so the next apply destroys and recreates it (terraform taint); untaint undoes the mark" + closedNote,
	}, bin, func(in AddressInput) ([]string, error) {
		return in.cmd("taint").pos("address", in.Address).done()
	})

	register(s, &mcp.Tool{
		Name:        "force_unlock",
		Description: "Forcibly release a state lock (terraform force-unlock) — only when no other run holds it" + closedNote,
	}, bin, func(in ForceUnlockInput) ([]string, error) {
		return in.cmd("force-unlock").pos("lock_id", in.LockID).done()
	})

	register(s, &mcp.Tool{
		Name:        "workspace_delete",
		Description: "Delete a workspace and its state (terraform workspace delete)" + closedNote,
	}, bin, func(in WorkspaceDeleteInput) ([]string, error) {
		return in.cmd("workspace", "delete").flag("force", in.Force).pos("name", in.Name).done()
	})
}
