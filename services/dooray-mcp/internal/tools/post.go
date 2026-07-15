// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/syakuis/pkg/climcp"
)

// PostListInput is the input for the post_list tool.
type PostListInput struct {
	Project       string   `json:"project" jsonschema:"Dooray project code"`
	Page          int      `json:"page,omitempty" jsonschema:"page number, 0-based (default: 0)"`
	Size          int      `json:"size,omitempty" jsonschema:"page size, max 100 (default: 20)"`
	Tags          []string `json:"tags,omitempty" jsonschema:"filter by tag IDs"`
	WorkflowClass []string `json:"workflow_class,omitempty" jsonschema:"filter by workflow class: backlog, registered, working, or closed"`
	WorkflowIDs   []string `json:"workflow_ids,omitempty" jsonschema:"filter by workflow IDs"`
	Subjects      []string `json:"subjects,omitempty" jsonschema:"filter by task subject"`
	Order         string   `json:"order,omitempty" jsonschema:"sort key: postDueAt, postUpdatedAt, or createdAt; prefix with - to reverse"`
}

// PostGetInput is the input for the post_get and post_done tools.
type PostGetInput struct {
	Project string `json:"project" jsonschema:"Dooray project code"`
	ID      string `json:"id" jsonschema:"task number or post ID"`
}

// PostCreateInput is the input for the post_create tool.
type PostCreateInput struct {
	Project string `json:"project" jsonschema:"Dooray project code"`
	Subject string `json:"subject" jsonschema:"task title"`
	Body    string `json:"body" jsonschema:"task body (markdown)"`
}

// PostUpdateInput is the input for the post_update tool.
type PostUpdateInput struct {
	Project string `json:"project" jsonschema:"Dooray project code"`
	ID      string `json:"id" jsonschema:"task number or post ID to update"`
	Subject string `json:"subject" jsonschema:"new task title"`
	Body    string `json:"body" jsonschema:"new task body (markdown)"`
}

// PostWorkflowInput is the input for the post_workflow tool.
type PostWorkflowInput struct {
	Project    string `json:"project" jsonschema:"Dooray project code"`
	ID         string `json:"id" jsonschema:"task number or post ID"`
	WorkflowID string `json:"workflow_id" jsonschema:"target workflow ID (project-specific)"`
}

func registerPost(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "post_list",
		Description: "List Dooray tasks (posts) in a project — results show the workflow name only, use workflow_list to resolve workflow IDs for filtering or post_workflow",
	}, bin, func(in PostListInput) []string {
		args := []string{"post", "list", "--project", in.Project}
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--size", in.Size)
		args = appendStrSlice(args, "--tag", in.Tags)
		args = appendStrSlice(args, "--workflow-class", in.WorkflowClass)
		args = appendStrSlice(args, "--workflow-id", in.WorkflowIDs)
		args = appendStrSlice(args, "--subject", in.Subjects)
		args = appendStr(args, "--order", in.Order)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "post_get",
		Description: "Show a Dooray task's details — the workflow field is a name only, use workflow_list to resolve its ID for post_workflow",
	}, bin, func(in PostGetInput) []string {
		return []string{"post", "get", in.ID, "--project", in.Project}
	})

	climcp.RegisterCLIToolWithTempFile(s, &mcp.Tool{
		Name:        "post_create",
		Description: "Create a new Dooray task (post)",
	}, bin, func(in PostCreateInput) []string {
		return []string{"post", "create", "--project", in.Project}
	}, func(in PostCreateInput) string {
		return renderMarkdown(in.Subject, in.Body)
	})

	climcp.RegisterCLIToolWithTempFile(s, &mcp.Tool{
		Name:        "post_update",
		Description: "Update an existing Dooray task's subject and body",
	}, bin, func(in PostUpdateInput) []string {
		return []string{"post", "update", "--project", in.Project, "--id", in.ID}
	}, func(in PostUpdateInput) string {
		return renderMarkdown(in.Subject, in.Body)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "post_done",
		Description: "Mark a Dooray task as done",
	}, bin, func(in PostGetInput) []string {
		return []string{"post", "done", in.ID, "--project", in.Project}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "post_workflow",
		Description: "Change a Dooray task's workflow (status) — use workflow_list first to find the target workflow_id",
	}, bin, func(in PostWorkflowInput) []string {
		return []string{"post", "workflow", in.ID, "--workflow-id", in.WorkflowID, "--project", in.Project}
	})
}
