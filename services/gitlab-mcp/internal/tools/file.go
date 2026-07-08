// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/syakuis/pkg/climcp"
)

// FileGetInput is the input for the file_get tool.
type FileGetInput struct {
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Path    string `json:"path" jsonschema:"repository file path"`
	Ref     string `json:"ref,omitempty" jsonschema:"branch, tag, or commit SHA (default: project default branch)"`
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
}
