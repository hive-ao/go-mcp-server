// @author Seok Kyun. Choi.
// @since 2026-10-09
package tools

import (
	"strings"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// EC2InstanceListInput is the input for the ec2_instance_list tool.
type EC2InstanceListInput struct {
	Scope
	State []string `json:"state,omitempty" jsonschema:"instance states to include (running, stopped, pending, ...); omit for all"`
	Tags  []string `json:"tags,omitempty" jsonschema:"tag filters as key=value; all must match"`
	Limit int      `json:"limit,omitempty" jsonschema:"max instances to return (default 50, max 500)"`
}

// ECSServiceListInput is the input for the ecs_service_list tool.
type ECSServiceListInput struct {
	Scope
	Cluster string `json:"cluster" jsonschema:"ECS cluster name or ARN"`
	Limit   int    `json:"limit,omitempty" jsonschema:"max services to return (default 50, max 500)"`
}

// ECSTaskListInput is the input for the ecs_task_list tool.
type ECSTaskListInput struct {
	Scope
	Cluster string `json:"cluster" jsonschema:"ECS cluster name or ARN"`
	Service string `json:"service,omitempty" jsonschema:"only tasks of this service"`
	Limit   int    `json:"limit,omitempty" jsonschema:"max tasks to return (default 50, max 500)"`
}

// RDSInstanceListInput is the input for the rds_instance_list tool.
type RDSInstanceListInput struct {
	Scope
	Limit int `json:"limit,omitempty" jsonschema:"max DB instances to return (default 50, max 500)"`
}

func registerCompute(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "ec2_instance_list",
		Description: "List EC2 instances (ID, name, state, type, IPs) with optional state and tag filters",
	}, bin, func(in EC2InstanceListInput) []string {
		args := []string{"ec2", "list"}
		args = appendStr(args, "--state", strings.Join(in.State, ","))
		for _, t := range in.Tags {
			args = append(args, "--tag", t)
		}
		args = appendInt(args, "--limit", in.Limit)
		return scopeArgs(args, in.Scope)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "ecs_service_list",
		Description: "List an ECS cluster's services with desired/running counts and deployment status",
	}, bin, func(in ECSServiceListInput) []string {
		args := appendInt([]string{"ecs", "services", in.Cluster}, "--limit", in.Limit)
		return scopeArgs(args, in.Scope)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "ecs_task_list",
		Description: "List an ECS cluster's tasks with status and stop reason, optionally for one service",
	}, bin, func(in ECSTaskListInput) []string {
		args := []string{"ecs", "tasks", in.Cluster}
		args = appendStr(args, "--service", in.Service)
		args = appendInt(args, "--limit", in.Limit)
		return scopeArgs(args, in.Scope)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "rds_instance_list",
		Description: "List RDS DB instances (identifier, engine, status, class)",
	}, bin, func(in RDSInstanceListInput) []string {
		args := appendInt([]string{"rds", "list"}, "--limit", in.Limit)
		return scopeArgs(args, in.Scope)
	})
}
