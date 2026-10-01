// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// RepoCloneInput is the input for the repo_clone tool.
type RepoCloneInput struct {
	ConfigPath string `json:"config_path,omitempty" jsonschema:"path to a git-cli config.yaml; omit to use the default (~/.git-cli/config.yaml)"`
	Group      string `json:"group,omitempty" jsonschema:"clone only the group whose name matches config.yaml's groups[].name; omit to clone every group"`
}

func registerClone(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "repo_clone",
		Description: "Bulk-clone every project defined in git-cli's config.yaml (or a single group). Repositories that already exist locally are skipped, not re-cloned",
	}, bin, func(in RepoCloneInput) []string {
		args := []string{"clone"}
		args = appendStr(args, "--config", in.ConfigPath)
		args = appendStr(args, "--group", in.Group)
		return args
	})
}
