// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DriveNoInput is the input of tools without parameters.
type DriveNoInput struct{ climcp.ProfileInput }

// DriveListInput is the input for drive_list.
type DriveListInput struct {
	climcp.ProfileInput
	Name      string `json:"name,omitempty" jsonschema:"files whose name contains this text"`
	Parent    string `json:"parent,omitempty" jsonschema:"folder ID to list (root for the top level)"`
	Query     string `json:"query,omitempty" jsonschema:"extra Drive search expression, e.g. mimeType = 'application/pdf'"`
	Trashed   bool   `json:"trashed,omitempty" jsonschema:"include trashed files"`
	AllDrives bool   `json:"all_drives,omitempty" jsonschema:"include shared drives"`
	DriveID   string `json:"drive_id,omitempty" jsonschema:"only this shared drive"`
	OrderBy   string `json:"order_by,omitempty" jsonschema:"e.g. modifiedTime desc, name"`
	Max       int    `json:"max,omitempty" jsonschema:"max files (default 25)"`
	PageToken string `json:"page_token,omitempty" jsonschema:"nextPageToken of the previous result"`
}

// DriveFileInput addresses one file or folder.
type DriveFileInput struct {
	climcp.ProfileInput
	ID string `json:"id" jsonschema:"file or folder ID"`
}

// DriveMkdirInput is the input for drive_mkdir.
type DriveMkdirInput struct {
	climcp.ProfileInput
	Name   string `json:"name" jsonschema:"folder name"`
	Parent string `json:"parent,omitempty" jsonschema:"parent folder ID (default My Drive root)"`
}

// DriveUploadInput is the input for drive_upload.
type DriveUploadInput struct {
	climcp.ProfileInput
	LocalFile string `json:"local_file" jsonschema:"path of the local file to upload"`
	Name      string `json:"name,omitempty" jsonschema:"name in Drive (default the file name)"`
	Parent    string `json:"parent,omitempty" jsonschema:"folder ID (default root)"`
	Mime      string `json:"mime,omitempty" jsonschema:"MIME type (default guessed from the extension)"`
}

// DriveUpdateContentInput is the input for drive_update_content.
type DriveUpdateContentInput struct {
	DriveFileInput
	LocalFile string `json:"local_file" jsonschema:"path of the local file with the new content"`
	Mime      string `json:"mime,omitempty" jsonschema:"MIME type (default guessed from the extension)"`
}

// DriveUpdateInput is the input for drive_update.
type DriveUpdateInput struct {
	DriveFileInput
	Name        string `json:"name,omitempty" jsonschema:"new name"`
	Description string `json:"description,omitempty" jsonschema:"new description"`
	Star        bool   `json:"star,omitempty" jsonschema:"add a star"`
	Unstar      bool   `json:"unstar,omitempty" jsonschema:"remove the star"`
}

// DriveMoveInput is the input for drive_move.
type DriveMoveInput struct {
	DriveFileInput
	To string `json:"to" jsonschema:"destination folder ID"`
}

// DriveCopyInput is the input for drive_copy.
type DriveCopyInput struct {
	DriveFileInput
	Name   string `json:"name,omitempty" jsonschema:"name of the copy"`
	Parent string `json:"parent,omitempty" jsonschema:"folder ID for the copy"`
}

// DriveExportInput is the input for drive_export.
type DriveExportInput struct {
	DriveFileInput
	Mime string `json:"mime" jsonschema:"MIME type to export to, e.g. application/pdf, text/csv"`
}

// DrivePermissionInput addresses one permission of a file.
type DrivePermissionInput struct {
	DriveFileInput
	PermissionID string `json:"permission_id" jsonschema:"permission ID from drive_permission_list"`
}

// DrivePermissionShareInput is the input for drive_permission_share.
type DrivePermissionShareInput struct {
	DriveFileInput
	Type    string `json:"type,omitempty" jsonschema:"user (default) | group | domain | anyone — domain and anyone are blocked by default"`
	Role    string `json:"role,omitempty" jsonschema:"reader (default) | commenter | writer | fileOrganizer | organizer"`
	Email   string `json:"email,omitempty" jsonschema:"user or group email"`
	Domain  string `json:"domain,omitempty" jsonschema:"domain (type domain)"`
	Notify  bool   `json:"notify,omitempty" jsonschema:"send a notification mail (blocked by default)"`
	Message string `json:"message,omitempty" jsonschema:"text for the notification mail (with notify)"`
}

// DrivePermissionUpdateInput is the input for drive_permission_update.
type DrivePermissionUpdateInput struct {
	DrivePermissionInput
	Role string `json:"role" jsonschema:"reader | commenter | writer | fileOrganizer | organizer"`
}

func registerDrive(s *mcp.Server, bin string) {
	reg(s, bin, "drive_about", "Show my account and storage quota", func(DriveNoInput) []string { return []string{"drive", "about"} })
	reg(s, bin, "drive_list", "List or search Drive files (trash excluded by default)", func(in DriveListInput) []string {
		args := appendString([]string{"drive", "list"}, "--name", in.Name)
		args = appendString(args, "--parent", in.Parent)
		args = appendString(args, "--query", in.Query)
		args = appendBool(args, "--trashed", in.Trashed)
		args = appendBool(args, "--all-drives", in.AllDrives)
		args = appendString(args, "--drive-id", in.DriveID)
		args = appendString(args, "--order-by", in.OrderBy)
		args = appendInt(args, "--max", in.Max)
		return appendString(args, "--page-token", in.PageToken)
	})
	reg(s, bin, "drive_view", "Show a file's metadata", func(in DriveFileInput) []string { return []string{"drive", "view", in.ID} })
	reg(s, bin, "drive_mkdir", "Create a folder", func(in DriveMkdirInput) []string {
		return appendString([]string{"drive", "mkdir", in.Name}, "--parent", in.Parent)
	})
	reg(s, bin, "drive_upload", "Upload a local file to Drive (the whole file is held in memory)", func(in DriveUploadInput) []string {
		args := appendString([]string{"drive", "upload", in.LocalFile}, "--name", in.Name)
		args = appendString(args, "--parent", in.Parent)
		return appendString(args, "--mime", in.Mime)
	})
	reg(s, bin, "drive_update_content", "Replace the content of an existing file with a local file", func(in DriveUpdateContentInput) []string {
		return appendString([]string{"drive", "update-content", in.ID, in.LocalFile}, "--mime", in.Mime)
	})
	reg(s, bin, "drive_update", "Change a file's name, description or star", func(in DriveUpdateInput) []string {
		args := appendString([]string{"drive", "update", in.ID}, "--name", in.Name)
		args = appendString(args, "--description", in.Description)
		args = appendBool(args, "--star", in.Star)
		return appendBool(args, "--unstar", in.Unstar)
	})
	reg(s, bin, "drive_move", "Move a file to another folder", func(in DriveMoveInput) []string {
		return []string{"drive", "move", in.ID, "--to", in.To}
	})
	reg(s, bin, "drive_copy", "Copy a file", func(in DriveCopyInput) []string {
		args := appendString([]string{"drive", "copy", in.ID}, "--name", in.Name)
		return appendString(args, "--parent", in.Parent)
	})
	reg(s, bin, "drive_trash", "Move a file to the trash (recoverable)", func(in DriveFileInput) []string { return []string{"drive", "trash", in.ID} })
	reg(s, bin, "drive_untrash", "Restore a file from the trash", func(in DriveFileInput) []string { return []string{"drive", "untrash", in.ID} })
	regFile(s, bin, "drive_download", "Download a file (Google Docs/Sheets are exported); returns the CLI metadata and the content base64-encoded", func(in DriveFileInput) []string {
		return []string{"drive", "download", in.ID}
	})
	regFile(s, bin, "drive_export", "Export a Google Doc/Sheet/Slides file to PDF, CSV etc.; returns the CLI metadata and the content base64-encoded", func(in DriveExportInput) []string {
		return []string{"drive", "export", in.ID, "--mime", in.Mime}
	})
	reg(s, bin, "drive_drives", "List the shared drives I can see", func(DriveNoInput) []string { return []string{"drive", "drives"} })

	reg(s, bin, "drive_permission_list", "Show who a file is shared with", func(in DriveFileInput) []string { return []string{"drive", "permission", "list", in.ID} })
	reg(s, bin, "drive_permission_share", "Share a file with a user or group. type domain/anyone (link sharing) and notify are blocked by default; plain user/group sharing without notification is open.", func(in DrivePermissionShareInput) []string {
		args := appendString([]string{"drive", "permission", "share", in.ID}, "--type", in.Type)
		args = appendString(args, "--role", in.Role)
		args = appendString(args, "--email", in.Email)
		args = appendString(args, "--domain", in.Domain)
		args = appendBool(args, "--notify", in.Notify)
		return appendString(args, "--message", in.Message)
	})
	reg(s, bin, "drive_permission_update", "Change the role of an existing share", func(in DrivePermissionUpdateInput) []string {
		return []string{"drive", "permission", "update", in.ID, in.PermissionID, "--role", in.Role}
	})
	reg(s, bin, "drive_permission_delete", "Remove a share (that person loses access)."+blocked, func(in DrivePermissionInput) []string {
		return []string{"drive", "permission", "delete", in.ID, in.PermissionID}
	})
	reg(s, bin, "drive_delete", "Permanently delete a file, bypassing the trash."+blocked, func(in DriveFileInput) []string { return []string{"drive", "delete", in.ID} })
	reg(s, bin, "drive_empty_trash", "Permanently delete everything in the trash."+blocked, func(DriveNoInput) []string { return []string{"drive", "empty-trash"} })
}
