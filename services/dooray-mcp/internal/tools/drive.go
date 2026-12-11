// @author Seok Kyun. Choi.
// @since 2026-09-08
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DriveListInput is the input for the drive_list tool.
type DriveListInput struct {
	climcp.ProfileInput
	Type  string `json:"type,omitempty" jsonschema:"drive type: private | project (default: private)"`
	Scope string `json:"scope,omitempty" jsonschema:"when type=project, its visibility: private | public"`
	State string `json:"state,omitempty" jsonschema:"project state: active | archived | deleted"`
}

// DriveGetInput is the input for the drive_get tool.
type DriveGetInput struct {
	climcp.ProfileInput
	DriveID string `json:"drive_id" jsonschema:"drive ID"`
}

// DriveChangesInput is the input for the drive_changes tool.
type DriveChangesInput struct {
	climcp.ProfileInput
	DriveID string `json:"drive_id" jsonschema:"drive ID"`
	Since   string `json:"since,omitempty" jsonschema:"cursor: the last seen revision (omit to start from the beginning)"`
	FileID  string `json:"file_id,omitempty" jsonschema:"tie-break cursor when multiple files share the same revision"`
	Size    int    `json:"size,omitempty" jsonschema:"number of changes to return (default 20, max 200)"`
}

// DriveFileListInput is the input for the drive_file_list tool.
type DriveFileListInput struct {
	climcp.ProfileInput
	Project string   `json:"project,omitempty" jsonschema:"Dooray project code — resolves that project's own drive; required unless drive_id is given"`
	DriveID string   `json:"drive_id,omitempty" jsonschema:"drive ID — required unless project is given"`
	Parent  string   `json:"parent,omitempty" jsonschema:"parent folder ID (omit to list the drive root)"`
	Type    string   `json:"type,omitempty" jsonschema:"set to folder to list only folders"`
	SubType []string `json:"sub_type,omitempty" jsonschema:"filter by sub type, e.g. root, trash"`
	Page    int      `json:"page,omitempty" jsonschema:"page number, 0-based (default: 0)"`
	Size    int      `json:"size,omitempty" jsonschema:"page size (default: 20)"`
}

// DriveFileGetInput is the input for the drive_file_get tool.
type DriveFileGetInput struct {
	climcp.ProfileInput
	FileID string `json:"file_id" jsonschema:"file ID"`
}

// DriveFileUploadInput is the input for the drive_file_upload tool.
type DriveFileUploadInput struct {
	climcp.ProfileInput
	Project       string `json:"project,omitempty" jsonschema:"Dooray project code — uploads into that project's own drive; required unless drive_id is given"`
	DriveID       string `json:"drive_id,omitempty" jsonschema:"drive ID — required unless project is given (e.g. to upload into a private drive)"`
	Parent        string `json:"parent,omitempty" jsonschema:"parent folder ID (omit to upload to the drive root)"`
	FileName      string `json:"file_name" jsonschema:"the file's name as it should appear in Dooray, e.g. report.pdf"`
	ContentBase64 string `json:"content_base64" jsonschema:"the file's content, base64-encoded"`
}

// DriveFileDownloadInput is the input for the drive_file_download tool.
type DriveFileDownloadInput struct {
	climcp.ProfileInput
	FileID string `json:"file_id" jsonschema:"file ID"`
}

// DriveFileUpdateInput is the input for the drive_file_update tool.
type DriveFileUpdateInput struct {
	climcp.ProfileInput
	FileID        string `json:"file_id" jsonschema:"file ID to upload a new version for"`
	FileName      string `json:"file_name" jsonschema:"the file's name for this new version, e.g. report.pdf"`
	ContentBase64 string `json:"content_base64" jsonschema:"the new content, base64-encoded"`
}

// DriveFileRenameInput is the input for the drive_file_rename tool.
type DriveFileRenameInput struct {
	climcp.ProfileInput
	FileID string `json:"file_id" jsonschema:"file or folder ID"`
	Name   string `json:"name" jsonschema:"new name"`
}

// DriveFileCopyInput is the input for the drive_file_copy tool.
type DriveFileCopyInput struct {
	climcp.ProfileInput
	FileID       string `json:"file_id" jsonschema:"file ID to copy"`
	DestDriveID  string `json:"dest_drive_id,omitempty" jsonschema:"destination drive ID (omit to copy within the same drive)"`
	DestFolderID string `json:"dest_folder_id" jsonschema:"destination folder ID"`
}

// DriveFileMoveInput is the input for the drive_file_move tool.
type DriveFileMoveInput struct {
	climcp.ProfileInput
	FileID       string `json:"file_id" jsonschema:"file ID to move"`
	DestFolderID string `json:"dest_folder_id" jsonschema:"destination folder ID, or \"trash\" to move to the trash bin (reversible — not a delete)"`
}

// DriveFolderCreateInput is the input for the drive_folder_create tool.
type DriveFolderCreateInput struct {
	climcp.ProfileInput
	Project        string `json:"project,omitempty" jsonschema:"Dooray project code — creates the folder in that project's own drive; required unless drive_id is given"`
	DriveID        string `json:"drive_id,omitempty" jsonschema:"drive ID — required unless project is given"`
	ParentFolderID string `json:"parent_folder_id" jsonschema:"parent folder ID (the drive root folder's ID can be found via drive_file_list, the entry with sub_type=root)"`
	Name           string `json:"name" jsonschema:"new folder's name"`
}

// DriveSharedLinkCreateInput is the input for the drive_shared_link_create tool.
type DriveSharedLinkCreateInput struct {
	climcp.ProfileInput
	FileID    string `json:"file_id" jsonschema:"file ID"`
	Scope     string `json:"scope,omitempty" jsonschema:"member | memberAndGuest | memberAndGuestAndExternal (default: member)"`
	ExpiresAt string `json:"expires_at" jsonschema:"expiry timestamp, RFC3339 (required — Dooray rejects a null expiry)"`
}

// DriveSharedLinkListInput is the input for the drive_shared_link_list tool.
type DriveSharedLinkListInput struct {
	climcp.ProfileInput
	FileID string `json:"file_id" jsonschema:"file ID"`
	Valid  *bool  `json:"valid,omitempty" jsonschema:"true (default) for currently-valid links, false for expired ones"`
}

// DriveSharedLinkGetInput is the input for the drive_shared_link_get tool.
type DriveSharedLinkGetInput struct {
	climcp.ProfileInput
	FileID string `json:"file_id" jsonschema:"file ID"`
	LinkID string `json:"link_id" jsonschema:"shared link ID"`
}

// DriveSharedLinkUpdateInput is the input for the drive_shared_link_update tool.
type DriveSharedLinkUpdateInput struct {
	climcp.ProfileInput
	FileID    string `json:"file_id" jsonschema:"file ID"`
	LinkID    string `json:"link_id" jsonschema:"shared link ID"`
	Scope     string `json:"scope" jsonschema:"member | memberAndGuest | memberAndGuestAndExternal (required — Dooray has no partial update)"`
	ExpiresAt string `json:"expires_at" jsonschema:"new expiry timestamp, RFC3339 (required — Dooray has no partial update)"`
}

// driveTarget appends either --drive-id or --project to args, matching
// dooray-cli's cliutil.ResolveDriveID priority (explicit drive ID first).
func driveTarget(args []string, driveID, project string) []string {
	if driveID != "" {
		return append(args, "--drive-id", driveID)
	}
	return appendStr(args, "--project", project)
}

func registerDrive(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_list",
		Annotations: readOnly,
		Description: "List Dooray drives visible to the token owner",
	}, bin, func(in DriveListInput) []string {
		args := []string{"drive", "list"}
		args = appendStr(args, "--type", in.Type)
		args = appendStr(args, "--scope", in.Scope)
		args = appendStr(args, "--state", in.State)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_get",
		Annotations: readOnly,
		Description: "Show a Dooray drive's details, including its members",
	}, bin, func(in DriveGetInput) []string {
		return []string{"drive", "get", in.DriveID}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_changes",
		Annotations: readOnly,
		Description: "List a Dooray drive's file changes since a cursor (revision) — for polling, not for browsing; use drive_file_list to browse",
	}, bin, func(in DriveChangesInput) []string {
		args := []string{"drive", "changes", in.DriveID}
		args = appendStr(args, "--since", in.Since)
		args = appendStr(args, "--file-id", in.FileID)
		args = appendInt(args, "--size", in.Size)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_file_list",
		Annotations: readOnly,
		Description: "List files/folders directly under a Dooray drive folder (omit parent for the drive root)",
	}, bin, func(in DriveFileListInput) []string {
		args := driveTarget([]string{"drive", "file", "list"}, in.DriveID, in.Project)
		args = appendStr(args, "--parent", in.Parent)
		args = appendStr(args, "--type", in.Type)
		args = appendStrSlice(args, "--sub-type", in.SubType)
		args = appendInt(args, "--page", in.Page)
		args = appendInt(args, "--size", in.Size)
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_file_get",
		Annotations: readOnly,
		Description: "Show a Dooray drive file's metadata",
	}, bin, func(in DriveFileGetInput) []string {
		return []string{"drive", "file", "get", in.FileID}
	})

	climcp.RegisterCLIToolWithNamedFile(s, &mcp.Tool{
		Name:        "drive_file_upload",
		Description: "Upload a new file into a Dooray drive folder",
	}, bin, func(in DriveFileUploadInput) []string {
		args := driveTarget([]string{"drive", "file", "upload"}, in.DriveID, in.Project)
		return appendStr(args, "--parent", in.Parent)
	}, func(in DriveFileUploadInput) string {
		return in.FileName
	}, func(in DriveFileUploadInput) string {
		return in.ContentBase64
	})

	climcp.RegisterCLIToolWithOutputFile(s, &mcp.Tool{
		Name:        "drive_file_download",
		Annotations: readOnly,
		Description: "Download a Dooray drive file's content — the result's content_base64 field carries the file bytes",
	}, bin, func(in DriveFileDownloadInput) []string {
		return []string{"drive", "file", "download", in.FileID}
	})

	climcp.RegisterCLIToolWithNamedFile(s, &mcp.Tool{
		Name:        "drive_file_update",
		Description: "Upload a new version of an existing Dooray drive file",
	}, bin, func(in DriveFileUpdateInput) []string {
		return []string{"drive", "file", "update", in.FileID}
	}, func(in DriveFileUpdateInput) string {
		return in.FileName
	}, func(in DriveFileUpdateInput) string {
		return in.ContentBase64
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_file_rename",
		Description: "Rename a Dooray drive file or folder (the only metadata Dooray allows changing after creation)",
	}, bin, func(in DriveFileRenameInput) []string {
		return []string{"drive", "file", "rename", in.FileID, "--name", in.Name}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_file_copy",
		Description: "Copy a Dooray drive file into another folder (optionally another drive)",
	}, bin, func(in DriveFileCopyInput) []string {
		args := []string{"drive", "file", "copy", in.FileID, "--dest-folder-id", in.DestFolderID}
		return appendStr(args, "--dest-drive-id", in.DestDriveID)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_file_move",
		Description: "Move a Dooray drive file to another folder. dest_folder_id=\"trash\" moves it to the trash bin — reversible (move it back with another call), not a delete",
	}, bin, func(in DriveFileMoveInput) []string {
		return []string{"drive", "file", "move", in.FileID, "--dest-folder-id", in.DestFolderID}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_folder_create",
		Description: "Create a new folder in a Dooray drive",
	}, bin, func(in DriveFolderCreateInput) []string {
		args := driveTarget([]string{"drive", "folder", "create", in.ParentFolderID}, in.DriveID, in.Project)
		return append(args, "--name", in.Name)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_shared_link_create",
		Description: "Create a shared link for a Dooray drive file (project admin or the file's creator only)",
	}, bin, func(in DriveSharedLinkCreateInput) []string {
		args := []string{"drive", "shared-link", "create", in.FileID, "--expires-at", in.ExpiresAt}
		return appendStr(args, "--scope", in.Scope)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_shared_link_list",
		Annotations: readOnly,
		Description: "List shared links created on a Dooray drive file",
	}, bin, func(in DriveSharedLinkListInput) []string {
		args := []string{"drive", "shared-link", "list", in.FileID}
		return appendOptBool(args, "--valid", in.Valid)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_shared_link_get",
		Annotations: readOnly,
		Description: "Show a Dooray drive file's shared link details",
	}, bin, func(in DriveSharedLinkGetInput) []string {
		return []string{"drive", "shared-link", "get", in.FileID, in.LinkID}
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_shared_link_update",
		Description: "Change a Dooray drive file's shared link scope and expiry (both required — Dooray has no partial update)",
	}, bin, func(in DriveSharedLinkUpdateInput) []string {
		return []string{"drive", "shared-link", "update", in.FileID, in.LinkID, "--scope", in.Scope, "--expires-at", in.ExpiresAt}
	})
}
