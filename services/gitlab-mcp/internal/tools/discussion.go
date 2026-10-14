// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// DiscussionListInput is the input for the discussion_list tool.
type DiscussionListInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	MRIID   int    `json:"mr_iid" jsonschema:"merge request IID"`
}

// DiscussionCreateInput is the input for the discussion_create tool.
type DiscussionCreateInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	MRIID   int    `json:"mr_iid" jsonschema:"merge request IID"`
	File    string `json:"file" jsonschema:"file path (new_path) to comment on"`
	Line    int    `json:"line" jsonschema:"line number in the new version of the file"`
	OldFile string `json:"old_file,omitempty" jsonschema:"old_path, if the file was renamed"`
	OldLine int    `json:"old_line,omitempty" jsonschema:"line number in the old version, for removed lines"`
	Body    string `json:"body" jsonschema:"comment text"`
}

// DiscussionResolveInput is the input for the discussion_resolve tool.
type DiscussionResolveInput struct {
	climcp.ProfileInput
	Project      string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	MRIID        int    `json:"mr_iid" jsonschema:"merge request IID"`
	DiscussionID string `json:"discussion_id" jsonschema:"discussion ID"`
	Unresolve    bool   `json:"unresolve,omitempty" jsonschema:"set to true to un-resolve instead of resolve"`
}

func registerDiscussion(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "discussion_list",
		Description: "List inline code-review discussions on a GitLab merge request",
	}, bin, func(in DiscussionListInput) []string {
		args := []string{"discussion", "list", strconv.Itoa(in.MRIID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "discussion_create",
		Description: "Post an inline code-review comment on a specific line of a GitLab merge request diff",
	}, bin, func(in DiscussionCreateInput) []string {
		args := []string{"discussion", "create", strconv.Itoa(in.MRIID),
			"--file", in.File,
			"--line", strconv.Itoa(in.Line),
			"--body", in.Body,
		}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--old-file", in.OldFile)
		args = appendInt(args, "--old-line", in.OldLine)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "discussion_resolve",
		Description: "Resolve (or un-resolve) an inline code-review discussion on a GitLab merge request",
	}, bin, func(in DiscussionResolveInput) []string {
		args := []string{"discussion", "resolve", strconv.Itoa(in.MRIID), in.DiscussionID}
		args = appendStr(args, "--project", in.Project)
		args = appendBool(args, "--unresolve", in.Unresolve)
		return args
	})
}
