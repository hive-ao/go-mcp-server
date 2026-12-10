// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DriveLsInput is the input for the drive_ls tool.
type DriveLsInput struct {
	Path string `json:"path,omitempty" jsonschema:"folder path relative to the iCloud Drive root (default: the root)"`
}

// DriveGetInput is the input for the drive_get tool.
type DriveGetInput struct {
	DrivePath string `json:"drive_path" jsonschema:"file path relative to the iCloud Drive root"`
	LocalPath string `json:"local_path" jsonschema:"local destination path"`
	Force     bool   `json:"force,omitempty" jsonschema:"overwrite an existing local file (blocked by default — allow list \"drive get --force\")"`
}

// DrivePutInput is the input for the drive_put tool.
type DrivePutInput struct {
	LocalPath string `json:"local_path" jsonschema:"local source file"`
	DrivePath string `json:"drive_path" jsonschema:"destination path relative to the iCloud Drive root"`
	Force     bool   `json:"force,omitempty" jsonschema:"overwrite an existing Drive file (blocked by default — allow list \"drive put --force\")"`
}

func registerDrive(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "drive_ls",
		Description: "List a folder of iCloud Drive (~/Library/Mobile Documents/com~apple~CloudDocs); cloud_only files must be downloaded in Finder before they can be copied",
	}, bin, func(in DriveLsInput) []string {
		args := []string{"drive", "ls"}
		if in.Path != "" {
			args = append(args, in.Path)
		}
		return args
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "drive_get",
		Description: "Copy an iCloud Drive file to a local path. Overwriting (force) cannot be undone — " +
			"blocked by default, runs only if the human listed \"drive get --force\" in the apple-cli allow list (~/.config/hive-cli/allow.yaml)",
	}, bin, func(in DriveGetInput) []string {
		args := []string{"drive", "get", in.DrivePath, in.LocalPath}
		return appendBool(args, "--force", in.Force)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "drive_put",
		Description: "Copy a local file into iCloud Drive. Overwriting (force) cannot be undone — " +
			"blocked by default, runs only if the human listed \"drive put --force\" in the apple-cli allow list (~/.config/hive-cli/allow.yaml)",
	}, bin, func(in DrivePutInput) []string {
		args := []string{"drive", "put", in.LocalPath, in.DrivePath}
		return appendBool(args, "--force", in.Force)
	})
}
