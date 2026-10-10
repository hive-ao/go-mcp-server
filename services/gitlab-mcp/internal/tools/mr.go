// @author Seok Kyun. Choi.
// @since 2026-07-08
package tools

import (
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

// MRListInput is the input for the mr_list tool.
type MRListInput struct {
	climcp.ProfileInput
	Project      string   `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Group        string   `json:"group,omitempty" jsonschema:"list merge requests across an entire group instead of a single project"`
	State        string   `json:"state,omitempty" jsonschema:"merge request state: opened, closed, merged, or all (default: opened)"`
	Assignee     string   `json:"assignee,omitempty" jsonschema:"filter by assignee username"`
	Labels       []string `json:"labels,omitempty" jsonschema:"filter by labels"`
	TargetBranch string   `json:"target_branch,omitempty" jsonschema:"filter by target branch"`
	SourceBranch string   `json:"source_branch,omitempty" jsonschema:"filter by source branch"`
	Author       string   `json:"author,omitempty" jsonschema:"filter by author username"`
	Page         int      `json:"page,omitempty" jsonschema:"page number (default: 1)"`
	PerPage      int      `json:"per_page,omitempty" jsonschema:"items per page, max 100 (default: 20)"`
	OrderBy      string   `json:"order_by,omitempty" jsonschema:"created_at or updated_at"`
	Sort         string   `json:"sort,omitempty" jsonschema:"asc or desc"`
}

// MRViewInput is the input for the mr_view and mr_diff tools.
type MRViewInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IID     int    `json:"iid" jsonschema:"merge request IID"`
}

// MRCreateInput is the input for the mr_create tool.
type MRCreateInput struct {
	climcp.ProfileInput
	Project            string   `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	Title              string   `json:"title" jsonschema:"merge request title"`
	SourceBranch       string   `json:"source_branch" jsonschema:"source branch name"`
	TargetBranch       string   `json:"target_branch" jsonschema:"target branch name"`
	Description        string   `json:"description,omitempty" jsonschema:"merge request description"`
	Assignees          []string `json:"assignees,omitempty" jsonschema:"assignee usernames (multiple allowed)"`
	Reviewers          []string `json:"reviewers,omitempty" jsonschema:"reviewer usernames (multiple allowed)"`
	Labels             []string `json:"labels,omitempty" jsonschema:"labels to apply"`
	MilestoneID        int      `json:"milestone_id,omitempty" jsonschema:"milestone ID"`
	RemoveSourceBranch bool     `json:"remove_source_branch,omitempty" jsonschema:"delete the source branch after merge"`
	Squash             bool     `json:"squash,omitempty" jsonschema:"squash commits on merge"`
	Draft              bool     `json:"draft,omitempty" jsonschema:"create as a draft merge request"`
}

// MRUpdateInput is the input for the mr_update tool.
type MRUpdateInput struct {
	climcp.ProfileInput
	Project            string   `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IID                int      `json:"iid" jsonschema:"merge request IID"`
	Title              string   `json:"title,omitempty" jsonschema:"new title"`
	Description        string   `json:"description,omitempty" jsonschema:"new description"`
	TargetBranch       string   `json:"target_branch,omitempty" jsonschema:"new target branch"`
	Assignees          []string `json:"assignees,omitempty" jsonschema:"replace assignees with these usernames (multiple allowed)"`
	Reviewers          []string `json:"reviewers,omitempty" jsonschema:"replace reviewers with these usernames (multiple allowed)"`
	AddLabels          []string `json:"add_labels,omitempty" jsonschema:"labels to add"`
	RemoveLabels       []string `json:"remove_labels,omitempty" jsonschema:"labels to remove"`
	MilestoneID        int      `json:"milestone_id,omitempty" jsonschema:"new milestone ID"`
	RemoveSourceBranch *bool    `json:"remove_source_branch,omitempty" jsonschema:"change the delete-source-branch-on-merge setting"`
	Squash             *bool    `json:"squash,omitempty" jsonschema:"change the squash-on-merge setting"`
}

// MRStateInput is the input for the mr_close and mr_reopen tools.
type MRStateInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IID     int    `json:"iid" jsonschema:"merge request IID"`
}

// MRApproveInput is the input for the mr_approve tool.
type MRApproveInput struct {
	climcp.ProfileInput
	Project string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IID     int    `json:"iid" jsonschema:"merge request IID"`
	SHA     string `json:"sha,omitempty" jsonschema:"pin the approval to this commit SHA (omit to approve regardless of the current head commit)"`
}

// MRMergeInput is the input for the mr_merge tool.
type MRMergeInput struct {
	climcp.ProfileInput
	Project                   string `json:"project,omitempty" jsonschema:"GitLab project path (group/project); omit to use the server's default project"`
	IID                       int    `json:"iid" jsonschema:"merge request IID"`
	Squash                    bool   `json:"squash,omitempty" jsonschema:"squash the commits into one before merging"`
	RemoveSourceBranch        bool   `json:"remove_source_branch,omitempty" jsonschema:"delete the source branch after merging"`
	MergeCommitMessage        string `json:"merge_commit_message,omitempty" jsonschema:"merge commit message"`
	SquashCommitMessage       string `json:"squash_commit_message,omitempty" jsonschema:"squash commit message (used with squash)"`
	SHA                       string `json:"sha,omitempty" jsonschema:"require the MR head to match this commit SHA, failing otherwise"`
	MergeWhenPipelineSucceeds bool   `json:"merge_when_pipeline_succeeds,omitempty" jsonschema:"queue the merge until the pipeline succeeds instead of merging now"`
}

func registerMR(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "mr_list",
		Description: "List GitLab merge requests for a project or group",
	}, bin, func(in MRListInput) []string {
		args := []string{"mr", "list"}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--group", in.Group)
		args = appendStr(args, "--state", in.State)
		args = appendStr(args, "--assignee", in.Assignee)
		args = appendStrSlice(args, "--label", in.Labels)
		args = appendStr(args, "--target-branch", in.TargetBranch)
		args = appendStr(args, "--source-branch", in.SourceBranch)
		args = appendStr(args, "--author", in.Author)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--per-page", in.PerPage)
		args = appendStr(args, "--order-by", in.OrderBy)
		args = appendStr(args, "--sort", in.Sort)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "mr_view",
		Description: "Show a GitLab merge request's details",
	}, bin, func(in MRViewInput) []string {
		args := []string{"mr", "view", strconv.Itoa(in.IID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "mr_diff",
		Description: "Show a GitLab merge request's changed files and diff",
	}, bin, func(in MRViewInput) []string {
		args := []string{"mr", "diff", strconv.Itoa(in.IID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "mr_create",
		Description: "Create a new GitLab merge request",
	}, bin, func(in MRCreateInput) []string {
		args := []string{"mr", "create",
			"--title", in.Title,
			"--source-branch", in.SourceBranch,
			"--target-branch", in.TargetBranch,
		}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--description", in.Description)
		args = appendStrSlice(args, "--assignee", in.Assignees)
		args = appendStrSlice(args, "--reviewer", in.Reviewers)
		args = appendStrSlice(args, "--label", in.Labels)
		args = appendInt(args, "--milestone-id", in.MilestoneID)
		args = appendBool(args, "--remove-source-branch", in.RemoveSourceBranch)
		args = appendBool(args, "--squash", in.Squash)
		args = appendBool(args, "--draft", in.Draft)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "mr_update",
		Description: "Update an existing GitLab merge request",
	}, bin, func(in MRUpdateInput) []string {
		args := []string{"mr", "update", strconv.Itoa(in.IID)}
		args = appendStr(args, "--project", in.Project)
		args = appendStr(args, "--title", in.Title)
		args = appendStr(args, "--description", in.Description)
		args = appendStr(args, "--target-branch", in.TargetBranch)
		args = appendStrSlice(args, "--assignee", in.Assignees)
		args = appendStrSlice(args, "--reviewer", in.Reviewers)
		args = appendStrSlice(args, "--label", in.AddLabels)
		args = appendStrSlice(args, "--unlabel", in.RemoveLabels)
		args = appendInt(args, "--milestone-id", in.MilestoneID)
		args = appendOptBool(args, "--remove-source-branch", in.RemoveSourceBranch)
		args = appendOptBool(args, "--squash", in.Squash)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "mr_close",
		Description: "Close a GitLab merge request (reversible via mr_reopen; does not delete it)",
	}, bin, func(in MRStateInput) []string {
		args := []string{"mr", "close", strconv.Itoa(in.IID), "--yes"}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "mr_reopen",
		Description: "Reopen a closed GitLab merge request",
	}, bin, func(in MRStateInput) []string {
		args := []string{"mr", "reopen", strconv.Itoa(in.IID)}
		return appendStr(args, "--project", in.Project)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "mr_approve",
		Description: "Approve a GitLab merge request",
	}, bin, func(in MRApproveInput) []string {
		args := []string{"mr", "approve", strconv.Itoa(in.IID)}
		args = appendStr(args, "--project", in.Project)
		return appendStr(args, "--sha", in.SHA)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "mr_merge",
		Description: "Merge a GitLab merge request. Whether the code is ready to merge is the reviewer's call, so only merge when the user has asked for it — do not infer it as the next step of a review. GitLab has no unmerge API, but the code effect is revertible with a normal revert commit",
	}, bin, func(in MRMergeInput) []string {
		args := []string{"mr", "merge", strconv.Itoa(in.IID), "--yes"}
		args = appendStr(args, "--project", in.Project)
		args = appendBool(args, "--squash", in.Squash)
		args = appendBool(args, "--remove-source-branch", in.RemoveSourceBranch)
		args = appendStr(args, "--merge-commit-message", in.MergeCommitMessage)
		args = appendStr(args, "--squash-commit-message", in.SquashCommitMessage)
		args = appendStr(args, "--sha", in.SHA)
		return appendBool(args, "--when-pipeline-succeeds", in.MergeWhenPipelineSucceeds)
	})
}
