// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// FileGetInput is the input for the file_get tool.
type FileGetInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Path    string `json:"path" jsonschema:"repository file path"`
	Ref     string `json:"ref,omitempty" jsonschema:"branch, tag, or commit SHA (default: project default branch)"`
}

// FileTreeInput is the input for the file_tree tool.
type FileTreeInput struct {
	climcp.ProfileInput
	Project   string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Path      string `json:"path,omitempty" jsonschema:"subdirectory to list (default: repository root)"`
	Ref       string `json:"ref,omitempty" jsonschema:"branch, tag, or commit SHA (default: project default branch)"`
	Recursive bool   `json:"recursive,omitempty" jsonschema:"list all subdirectories recursively"`
	Page      int    `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage   int    `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
}

func registerFile(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "file_get",
		Description: "Read a file's full content from a GitLab repository",
	}, bin, func(in FileGetInput) []string {
		args := []string{"file", "get", in.Path}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--ref", in.Ref)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "file_tree",
		Description: "List the files and directories in a GitLab repository",
	}, bin, func(in FileTreeInput) []string {
		args := []string{"file", "tree"}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--path", in.Path)
		args = appendStr(args, "--ref", in.Ref)
		args = appendBool(args, "--recursive", in.Recursive)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		return args
	})
}
