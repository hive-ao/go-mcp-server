// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// PostListInput is the input for the post_list tool.
type PostListInput struct {
	climcp.ProfileInput
	Project       string   `json:"project" jsonschema:"Dooray project code"`
	Page          int      `json:"page,omitempty" jsonschema:"page number, 0-based (default: 0)"`
	Size          int      `json:"size,omitempty" jsonschema:"page size, max 100 (default: 20)"`
	Tags          []string `json:"tags,omitempty" jsonschema:"filter by tag IDs"`
	WorkflowClass []string `json:"workflow_class,omitempty" jsonschema:"filter by workflow class: backlog, registered, working, or closed"`
	WorkflowIDs   []string `json:"workflow_ids,omitempty" jsonschema:"filter by workflow IDs"`
	Subjects      []string `json:"subjects,omitempty" jsonschema:"filter by task subject"`
	Order         string   `json:"order,omitempty" jsonschema:"sort key: postDueAt, postUpdatedAt, or createdAt; prefix with - to reverse"`
	FromEmail     string   `json:"from_email,omitempty" jsonschema:"filter by author email"`
	FromMembers   []string `json:"from_members,omitempty" jsonschema:"filter by author organization member IDs"`
	Assignees     []string `json:"assignees,omitempty" jsonschema:"filter by assignee organization member IDs"`
	AssigneeCount *int     `json:"assignee_count,omitempty" jsonschema:"0 for unassigned tasks; 1 with assignees for exactly one assignee"`
	CCMembers     []string `json:"cc_members,omitempty" jsonschema:"filter by reference organization member IDs"`
	ParentID      string   `json:"parent_id,omitempty" jsonschema:"parent post ID for listing child tasks"`
	MilestoneIDs  []string `json:"milestone_ids,omitempty" jsonschema:"filter by stage IDs"`
	CreatedAt     string   `json:"created_at,omitempty" jsonschema:"Dooray date pattern such as today, thisweek, prev-7d, next-7d, or ISO8601 range"`
	UpdatedAt     string   `json:"updated_at,omitempty" jsonschema:"Dooray date pattern"`
	DueAt         string   `json:"due_at,omitempty" jsonschema:"Dooray date pattern"`
}

// PostGetInput is the input for the post_get and post_done tools.
type PostGetInput struct {
	climcp.ProfileInput
	Project string `json:"project" jsonschema:"Dooray project code"`
	ID      string `json:"id" jsonschema:"task number or post ID"`
}

// PostCreateInput is the input for the post_create tool.
type PostCreateInput struct {
	climcp.ProfileInput
	Project     string   `json:"project" jsonschema:"Dooray project code"`
	Subject     string   `json:"subject" jsonschema:"task title"`
	Body        string   `json:"body" jsonschema:"task body (markdown)"`
	Assignees   []string `json:"assignees,omitempty" jsonschema:"assignee organization member IDs; use member_project_list to discover"`
	CCMembers   []string `json:"cc_members,omitempty" jsonschema:"reference organization member IDs"`
	DueDate     string   `json:"due_date,omitempty" jsonschema:"due date in ISO8601"`
	MilestoneID string   `json:"milestone_id,omitempty" jsonschema:"stage ID; use milestone_list to discover"`
	Tags        []string `json:"tags,omitempty" jsonschema:"tag IDs"`
	Priority    string   `json:"priority,omitempty" jsonschema:"highest, high, normal, low, lowest, or none"`
}

// PostUpdateInput is the input for the post_update tool.
type PostUpdateInput struct {
	climcp.ProfileInput
	Project     string    `json:"project" jsonschema:"Dooray project code"`
	ID          string    `json:"id" jsonschema:"task number or post ID to update"`
	Subject     string    `json:"subject" jsonschema:"new task title"`
	Body        string    `json:"body" jsonschema:"new task body (markdown)"`
	Assignees   *[]string `json:"assignees,omitempty" jsonschema:"replacement assignee IDs; empty array clears"`
	CCMembers   *[]string `json:"cc_members,omitempty" jsonschema:"replacement reference IDs; empty array clears"`
	DueDate     *string   `json:"due_date,omitempty" jsonschema:"replacement ISO8601 due date"`
	MilestoneID *string   `json:"milestone_id,omitempty" jsonschema:"replacement stage ID"`
	Tags        *[]string `json:"tags,omitempty" jsonschema:"replacement tag IDs; empty array clears"`
	Priority    *string   `json:"priority,omitempty" jsonschema:"replacement priority"`
}

// PostWorkflowInput is the input for the post_workflow tool.
type PostWorkflowInput struct {
	climcp.ProfileInput
	Project    string `json:"project" jsonschema:"Dooray project code"`
	ID         string `json:"id" jsonschema:"task number or post ID"`
	WorkflowID string `json:"workflow_id" jsonschema:"target workflow ID (project-specific)"`
}

func registerPost(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "post_list",
		Annotations: readOnly,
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
		args = appendStr(args, "--from-email", in.FromEmail)
		args = appendStrSlice(args, "--from-member", in.FromMembers)
		args = appendStrSlice(args, "--assignee", in.Assignees)
		args = appendOptInt(args, "--assignee-count", in.AssigneeCount)
		args = appendStrSlice(args, "--cc", in.CCMembers)
		args = appendStr(args, "--parent-id", in.ParentID)
		args = appendStrSlice(args, "--milestone-id", in.MilestoneIDs)
		args = appendStr(args, "--created-at", in.CreatedAt)
		args = appendStr(args, "--updated-at", in.UpdatedAt)
		args = appendStr(args, "--due-at", in.DueAt)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "post_get",
		Annotations: readOnly,
		Description: "Show a Dooray task's details — the workflow field is a name only, use workflow_list to resolve its ID for post_workflow",
	}, bin, func(in PostGetInput) []string {
		return []string{"post", "get", in.ID, "--project", in.Project}
	})

	climcp.RegisterCLIToolWithTempFile(s, &mcp.Tool{
		Name:        "post_create",
		Description: "Create a new Dooray task (post)",
	}, bin, func(in PostCreateInput) []string {
		args := []string{"post", "create", "--project", in.Project, "--subject", in.Subject}
		args = appendStrSlice(args, "--assignee", in.Assignees)
		args = appendStrSlice(args, "--cc", in.CCMembers)
		args = appendStr(args, "--due-date", in.DueDate)
		args = appendStr(args, "--milestone-id", in.MilestoneID)
		args = appendStrSlice(args, "--tag", in.Tags)
		args = appendStr(args, "--priority", in.Priority)
		return args
	}, func(in PostCreateInput) string {
		return in.Body
	})

	climcp.RegisterCLIToolWithTempFile(s, &mcp.Tool{
		Name:        "post_update",
		Description: "Update an existing Dooray task's subject and body",
	}, bin, func(in PostUpdateInput) []string {
		args := []string{"post", "update", "--project", in.Project, "--id", in.ID, "--subject", in.Subject}
		args = appendOptStrSlice(args, "--assignee", in.Assignees)
		args = appendOptStrSlice(args, "--cc", in.CCMembers)
		args = appendOptStr(args, "--due-date", in.DueDate)
		args = appendOptStr(args, "--milestone-id", in.MilestoneID)
		args = appendOptStrSlice(args, "--tag", in.Tags)
		args = appendOptStr(args, "--priority", in.Priority)
		return args
	}, func(in PostUpdateInput) string {
		return in.Body
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "post_children", Annotations: readOnly, Description: "List a Dooray task's direct child tasks without changing the parent-child relationship",
	}, bin, func(in PostGetInput) []string {
		return []string{"post", "children", in.ID, "--project", in.Project}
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
