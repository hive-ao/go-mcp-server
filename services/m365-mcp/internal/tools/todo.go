// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TodoListsInput is the input for todo_lists.
type TodoListsInput struct {
	Limit int `json:"limit,omitempty" jsonschema:"max lists (default 50)"`
}

// TodoListCreateInput is the input for todo_list_create.
type TodoListCreateInput struct {
	Name string `json:"name" jsonschema:"new list name"`
}

// TodoListRenameInput is the input for todo_list_rename.
type TodoListRenameInput struct {
	ListID string `json:"list_id" jsonschema:"To Do list ID"`
	Name   string `json:"name" jsonschema:"new list name"`
}

// TodoTasksInput is the input for todo_tasks.
type TodoTasksInput struct {
	ListID string `json:"list_id" jsonschema:"To Do list ID"`
	Status string `json:"status,omitempty" jsonschema:"notStarted | inProgress | completed | waitingOnOthers | deferred"`
	Limit  int    `json:"limit,omitempty" jsonschema:"max tasks (default 50)"`
}

// TodoTaskInput is the input for tools that address one task.
type TodoTaskInput struct {
	ListID string `json:"list_id" jsonschema:"To Do list ID"`
	TaskID string `json:"task_id" jsonschema:"task ID"`
}

// TodoTaskCreateInput is the input for todo_task_create.
type TodoTaskCreateInput struct {
	ListID     string `json:"list_id" jsonschema:"To Do list ID"`
	Title      string `json:"title" jsonschema:"task title"`
	Body       string `json:"body,omitempty" jsonschema:"note"`
	Due        string `json:"due,omitempty" jsonschema:"due date YYYY-MM-DD"`
	Importance string `json:"importance,omitempty" jsonschema:"low | normal | high"`
}

// TodoTaskUpdateInput is the input for todo_task_update.
type TodoTaskUpdateInput struct {
	TodoTaskInput
	Title      string `json:"title,omitempty" jsonschema:"new title"`
	Body       string `json:"body,omitempty" jsonschema:"new note"`
	Due        string `json:"due,omitempty" jsonschema:"new due date YYYY-MM-DD"`
	Importance string `json:"importance,omitempty" jsonschema:"low | normal | high"`
	Status     string `json:"status,omitempty" jsonschema:"notStarted | inProgress | completed | waitingOnOthers | deferred"`
}

func registerTodo(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{Name: "todo_lists", Description: "List Microsoft To Do lists"}, bin,
		func(in TodoListsInput) []string { return appendInt([]string{"todo", "lists"}, "--limit", in.Limit) })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "todo_list_create", Description: "Create a To Do list"}, bin,
		func(in TodoListCreateInput) []string { return []string{"todo", "list", "create", in.Name} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "todo_list_rename", Description: "Rename a To Do list"}, bin,
		func(in TodoListRenameInput) []string { return []string{"todo", "list", "rename", in.ListID, in.Name} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "todo_tasks", Description: "List the tasks of a To Do list"}, bin,
		func(in TodoTasksInput) []string {
			args := appendString([]string{"todo", "tasks", in.ListID}, "--status", in.Status)
			return appendInt(args, "--limit", in.Limit)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "todo_task_view", Description: "Read one To Do task"}, bin,
		func(in TodoTaskInput) []string { return []string{"todo", "task", "view", in.ListID, in.TaskID} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "todo_task_create", Description: "Add a task to a To Do list"}, bin,
		func(in TodoTaskCreateInput) []string {
			args := []string{"todo", "task", "create", in.ListID, "--title", in.Title}
			args = appendString(args, "--body", in.Body)
			args = appendString(args, "--due", in.Due)
			return appendString(args, "--importance", in.Importance)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "todo_task_update", Description: "Change a To Do task (only the fields given)"}, bin,
		func(in TodoTaskUpdateInput) []string {
			args := appendString([]string{"todo", "task", "update", in.ListID, in.TaskID}, "--title", in.Title)
			args = appendString(args, "--body", in.Body)
			args = appendString(args, "--due", in.Due)
			args = appendString(args, "--importance", in.Importance)
			return appendString(args, "--status", in.Status)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "todo_task_done", Description: "Mark a To Do task completed"}, bin,
		func(in TodoTaskInput) []string { return []string{"todo", "task", "done", in.ListID, in.TaskID} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "todo_task_reopen", Description: "Reopen a completed To Do task"}, bin,
		func(in TodoTaskInput) []string { return []string{"todo", "task", "reopen", in.ListID, in.TaskID} })
}
