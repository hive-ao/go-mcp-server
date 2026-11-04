package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ReleaseListInput is the input for the release_list tool.
type ReleaseListInput struct {
	climcp.ProfileInput
	Repo  string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Limit int    `json:"limit,omitempty" jsonschema:"maximum releases (default 30)"`
}

// ReleaseViewInput is the input for the release_view tool.
type ReleaseViewInput struct {
	climcp.ProfileInput
	Repo string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Tag  string `json:"tag" jsonschema:"release tag"`
}

// ReleaseCreateInput is the input for the release_create tool.
type ReleaseCreateInput struct {
	climcp.ProfileInput
	Repo          string   `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Tag           string   `json:"tag" jsonschema:"tag to release; created from target when it does not exist"`
	Files         []string `json:"files,omitempty" jsonschema:"local file paths (on this machine) to upload as assets"`
	Title         string   `json:"title,omitempty" jsonschema:"release title (default: the tag)"`
	Notes         string   `json:"notes,omitempty" jsonschema:"release notes (markdown)"`
	GenerateNotes bool     `json:"generate_notes,omitempty" jsonschema:"let GitHub generate the notes"`
	Target        string   `json:"target,omitempty" jsonschema:"branch or commit to tag when the tag does not exist"`
	Draft         bool     `json:"draft,omitempty" jsonschema:"create as a draft"`
	Prerelease    bool     `json:"prerelease,omitempty" jsonschema:"mark as a prerelease"`
	Latest        string   `json:"latest,omitempty" jsonschema:"mark as latest: true, false or legacy (default GitHub decides)"`
}

// ReleaseUploadInput is the input for the release_upload tool.
type ReleaseUploadInput struct {
	climcp.ProfileInput
	Repo    string   `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Tag     string   `json:"tag" jsonschema:"existing release tag"`
	Files   []string `json:"files" jsonschema:"local file paths (on this machine) to upload as assets"`
	Clobber bool     `json:"clobber,omitempty" jsonschema:"replace an existing asset of the same name (deletes the old one) — closed by default, needs a person's allow-list entry"`
}

// SecretListInput is the input for the secret_list tool.
type SecretListInput struct {
	climcp.ProfileInput
	Repo string `json:"repo,omitempty" jsonschema:"repository (owner/repo); omit to use GITHUB_CLI_REPO"`
	Env  string `json:"env,omitempty" jsonschema:"environment name to list environment secrets instead of repository secrets"`
}

// APIGetInput is the input for the api_get tool.
type APIGetInput struct {
	climcp.ProfileInput
	Repo     string   `json:"repo,omitempty" jsonschema:"repository (owner/repo) that fills {owner}/{repo} in the path; omit to use GITHUB_CLI_REPO"`
	Path     string   `json:"path" jsonschema:"REST API path, e.g. repos/{owner}/{repo}/commits"`
	Query    []string `json:"query,omitempty" jsonschema:"query parameters as key=value"`
	Paginate bool     `json:"paginate,omitempty" jsonschema:"collect every page of an array response"`
}

func registerRelease(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "release_list",
		Description: "List GitHub Releases (newest first) with tag, draft/prerelease flags and asset count",
	}, bin, func(in ReleaseListInput) []string {
		return appendInt(appendStr([]string{"release", "list"}, "--repo", in.Repo), "--limit", in.Limit)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "release_view",
		Description: "Show one GitHub Release with its notes and assets (drafts are not found by tag — use release_list)",
	}, bin, func(in ReleaseViewInput) []string {
		return appendStr([]string{"release", "view", in.Tag}, "--repo", in.Repo)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "release_create",
		Description: "Create a GitHub Release (and the tag from target when missing), uploading local files as assets",
	}, bin, func(in ReleaseCreateInput) []string {
		args := appendStr([]string{"release", "create", in.Tag}, "--repo", in.Repo)
		args = appendStr(args, "--title", in.Title)
		args = appendStr(args, "--notes", in.Notes)
		args = appendBool(args, "--generate-notes", in.GenerateNotes)
		args = appendStr(args, "--target", in.Target)
		args = appendBool(args, "--draft", in.Draft)
		args = appendBool(args, "--prerelease", in.Prerelease)
		args = appendStr(args, "--latest", in.Latest)
		return append(args, in.Files...)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "release_upload",
		Description: "Upload local files as assets of an existing GitHub Release; an existing asset name is refused unless clobber" + closedNote + " (only for clobber)",
	}, bin, func(in ReleaseUploadInput) []string {
		args := appendStr([]string{"release", "upload", in.Tag}, "--repo", in.Repo)
		args = appendBool(args, "--clobber", in.Clobber)
		return append(args, in.Files...)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "secret_list",
		Description: "List GitHub Actions secret names with created/updated times (values are never readable)",
	}, bin, func(in SecretListInput) []string {
		return appendStr(appendStr([]string{"secret", "list"}, "--repo", in.Repo), "--env", in.Env)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "api_get",
		Description: "Call the GitHub REST API with GET only (read-only escape hatch); returns the JSON response",
	}, bin, func(in APIGetInput) []string {
		args := appendStr([]string{"api", in.Path}, "--repo", in.Repo)
		args = appendStrSlice(args, "-f", in.Query)
		return appendBool(args, "--paginate", in.Paginate)
	})
}
