// @author Seok Kyun. Choi.
// @since 2026-07-13
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// FileGetInput is the input for the file_get tool.
type FileGetInput struct {
	climcp.ProfileInput
	Repo string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Path string `json:"path" jsonschema:"file path within the repository"`
	Ref  string `json:"ref,omitempty" jsonschema:"branch, tag, or commit SHA; omit to use the repository's default branch"`
}

func registerFile(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "file_get",
		Description: "Fetch a repository file's full content — use together with pr_diff for AI code review context",
	}, bin, func(in FileGetInput) []string {
		args := []string{"file", "get", in.Path}
		args = appendStr(args, "--repo", in.Repo)
		args = appendStr(args, "--ref", in.Ref)
		return args
	})
}
