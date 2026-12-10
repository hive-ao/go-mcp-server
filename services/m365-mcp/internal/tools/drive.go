// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DriveInfoInput is the input for drive_info.
type DriveInfoInput struct{}

// DriveLsInput is the input for drive_ls.
type DriveLsInput struct {
	Path  string `json:"path,omitempty" jsonschema:"folder path (/Docs) or ID (default: the root)"`
	Limit int    `json:"limit,omitempty" jsonschema:"max items (default 100)"`
}

// DriveItemInput is the input for tools that address one file or folder.
type DriveItemInput struct {
	Item string `json:"item" jsonschema:"path (/Docs/a.txt) or item ID"`
}

// DriveSearchInput is the input for drive_search.
type DriveSearchInput struct {
	Query string `json:"query" jsonschema:"search text (name or content)"`
	Limit int    `json:"limit,omitempty" jsonschema:"max items (default 25)"`
}

// DriveMkdirInput is the input for drive_mkdir.
type DriveMkdirInput struct {
	Parent string `json:"parent" jsonschema:"parent folder path or ID"`
	Name   string `json:"name" jsonschema:"new folder name (fails when it exists)"`
}

// DriveUploadInput is the input for drive_upload.
type DriveUploadInput struct {
	LocalFile string `json:"local_file" jsonschema:"path of a file on the machine running this server"`
	Dest      string `json:"dest" jsonschema:"OneDrive path to upload to (fails when it exists)"`
	Overwrite bool   `json:"overwrite,omitempty" jsonschema:"replace an existing file — overwrites its content, so it needs the allow list"`
}

// DriveMoveInput is the input for drive_move.
type DriveMoveInput struct {
	DriveItemInput
	Name string `json:"name,omitempty" jsonschema:"new name"`
	To   string `json:"to,omitempty" jsonschema:"destination folder (/path or ID)"`
}

// DriveShareInput is the input for drive_share.
type DriveShareInput struct {
	DriveItemInput
	Type  string `json:"type,omitempty" jsonschema:"view | edit (default view)"`
	Scope string `json:"scope,omitempty" jsonschema:"organization | anonymous (default organization)"`
}

func registerDrive(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{Name: "drive_info", Description: "Show the OneDrive drive info (quota)"}, bin,
		func(DriveInfoInput) []string { return []string{"drive", "info"} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "drive_ls", Description: "List the items of a OneDrive folder (default: the root)"}, bin,
		func(in DriveLsInput) []string {
			args := []string{"drive", "ls"}
			if in.Path != "" {
				args = append(args, in.Path)
			}
			return appendInt(args, "--limit", in.Limit)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "drive_view", Description: "Show a OneDrive file or folder's info"}, bin,
		func(in DriveItemInput) []string { return []string{"drive", "view", in.Item} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "drive_search", Description: "Find OneDrive files by name or content"}, bin,
		func(in DriveSearchInput) []string {
			return appendInt([]string{"drive", "search", in.Query}, "--limit", in.Limit)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "drive_mkdir", Description: "Create a OneDrive folder (fails when the name exists)"}, bin,
		func(in DriveMkdirInput) []string { return []string{"drive", "mkdir", in.Parent, in.Name} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "drive_upload", Description: "Upload a local file to OneDrive; fails when the target exists. overwrite=true replaces it." + blocked + " Only overwrite=true is blocked."}, bin,
		func(in DriveUploadInput) []string {
			return appendBool([]string{"drive", "upload", in.LocalFile, in.Dest}, "--overwrite", in.Overwrite)
		})

	climcp.RegisterCLIToolWithOutputFile(s, &mcp.Tool{Name: "drive_download", Description: "Download a OneDrive file; returns the CLI metadata and the content base64-encoded"}, bin,
		func(in DriveItemInput) []string { return []string{"drive", "download", in.Item} })

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "drive_move", Description: "Rename and/or move a OneDrive file or folder"}, bin,
		func(in DriveMoveInput) []string {
			args := appendString([]string{"drive", "move", in.Item}, "--name", in.Name)
			return appendString(args, "--to", in.To)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "drive_share", Description: "Create a sharing link. Anyone with the link can open the file and the link cannot be revoked afterwards." + blocked}, bin,
		func(in DriveShareInput) []string {
			args := appendString([]string{"drive", "share", in.Item}, "--type", in.Type)
			return appendString(args, "--scope", in.Scope)
		})

	climcp.RegisterCLITool(s, &mcp.Tool{Name: "drive_permissions", Description: "Show who an item is shared with and by which links"}, bin,
		func(in DriveItemInput) []string { return []string{"drive", "permissions", in.Item} })
}
