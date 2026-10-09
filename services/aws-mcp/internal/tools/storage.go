// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// LogsTailInput is the input for the logs_tail tool.
type LogsTailInput struct {
	Scope
	Group  string `json:"group" jsonschema:"CloudWatch Logs group name (e.g. /ecs/my-app)"`
	Since  string `json:"since,omitempty" jsonschema:"how far back to read, e.g. 15m, 1h (default 15m)"`
	Filter string `json:"filter,omitempty" jsonschema:"CloudWatch filter pattern, e.g. ERROR"`
	Limit  int    `json:"limit,omitempty" jsonschema:"max log lines to return (default 100)"`
}

// S3ObjectListInput is the input for the s3_object_list tool.
type S3ObjectListInput struct {
	Scope
	Bucket string `json:"bucket" jsonschema:"S3 bucket name"`
	Prefix string `json:"prefix,omitempty" jsonschema:"key prefix filter"`
	Limit  int    `json:"limit,omitempty" jsonschema:"max objects to return (default 50, max 500)"`
}

// SSMParameterListInput is the input for the ssm_parameter_list tool.
type SSMParameterListInput struct {
	Scope
	Path  string `json:"path,omitempty" jsonschema:"parameter path prefix, e.g. /app/prod/"`
	Limit int    `json:"limit,omitempty" jsonschema:"max parameters to return (default 50, max 500)"`
}

func registerStorage(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "logs_tail",
		Description: "Read recent CloudWatch Logs events from a log group (default last 15 minutes, 100 lines)",
	}, bin, func(in LogsTailInput) []string {
		args := []string{"logs", "tail", in.Group}
		args = appendStr(args, "--since", in.Since)
		args = appendStr(args, "--filter", in.Filter)
		args = appendInt(args, "--limit", in.Limit)
		return scopeArgs(args, in.Scope)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "s3_object_list",
		Description: "List objects in an S3 bucket: key, size, last-modified. Object contents are never read.",
	}, bin, func(in S3ObjectListInput) []string {
		args := []string{"s3", "ls", in.Bucket}
		args = appendStr(args, "--prefix", in.Prefix)
		args = appendInt(args, "--limit", in.Limit)
		return scopeArgs(args, in.Scope)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "ssm_parameter_list",
		Description: "List SSM Parameter Store parameters: name, type, version, last-modified. Values are never returned.",
	}, bin, func(in SSMParameterListInput) []string {
		args := appendStr([]string{"ssm", "list"}, "--path", in.Path)
		args = appendInt(args, "--limit", in.Limit)
		return scopeArgs(args, in.Scope)
	})
}
