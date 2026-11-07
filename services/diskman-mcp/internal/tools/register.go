// @author Seok Kyun. Choi.
// @since 2026-11-05

// Package tools registers diskman-mcp's tools. Each calls the diskman
// binary (hive-ao/go-diskman) in --agent mode.
package tools

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// UsageInput is the input for disk_usage.
type UsageInput struct {
	Paths       []string `json:"paths,omitempty" jsonschema:"directories to scan (default: diskman's default, the home directory)"`
	Depth       int      `json:"depth,omitempty" jsonschema:"max tree depth (default 4)"`
	Threshold   float64  `json:"threshold,omitempty" jsonschema:"expand only children at least this fraction (0-1) of their parent (default 0.05)"`
	Top         int      `json:"top,omitempty" jsonschema:"max entries per level (default 10)"`
	NoVolume    bool     `json:"no_volume,omitempty" jsonschema:"skip the whole-volume (df) summary"`
	Concurrency int      `json:"concurrency,omitempty" jsonschema:"scan workers (default auto)"`
}

// CleanListInput is the input for clean_list.
type CleanListInput struct {
	Only     []string `json:"only,omitempty" jsonschema:"limit to these rule IDs"`
	Rules    bool     `json:"rules,omitempty" jsonschema:"list the merged cleanup rules and where each came from instead of candidates"`
	Discover bool     `json:"discover,omitempty" jsonschema:"list large cache/log/temp locations no rule covers — clues for a person, not deletion candidates"`
}

// CleanDeleteInput is the input for clean_delete.
type CleanDeleteInput struct {
	Only []string `json:"only" jsonschema:"rule IDs from clean_list"`
}

// MemInput is the input for mem_usage.
type MemInput struct {
	Top    int  `json:"top,omitempty" jsonschema:"apps to show (default 10, 0 = all)"`
	PIDs   bool `json:"pids,omitempty" jsonschema:"include each app's processes (PID, cwd)"`
	Sample int  `json:"sample,omitempty" jsonschema:"read twice this many seconds apart (1-60) to add CPU activity — near 0 suggests idle"`
}

// MemKillInput is the input for mem_kill.
type MemKillInput struct {
	PIDs   []int  `json:"pids,omitempty" jsonschema:"process IDs to terminate"`
	App    string `json:"app,omitempty" jsonschema:"terminate every process of this app (exact name, case-insensitive)"`
	DryRun bool   `json:"dry_run,omitempty" jsonschema:"only resolve and return the targets; sends no signal (always allowed)"`
}

// RegisterAll registers every diskman-mcp tool on server.
func RegisterAll(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "disk_usage",
		Description: "Disk usage tree of directories, largest first (actual allocated blocks, mount boundaries respected), plus the volume (df) summary. Read-only",
	}, bin, func(in UsageInput) ([]string, error) {
		var args []string
		if in.Depth > 0 {
			args = append(args, "--depth", strconv.Itoa(in.Depth))
		}
		if in.Threshold > 0 {
			args = append(args, "--threshold", strconv.FormatFloat(in.Threshold, 'f', -1, 64))
		}
		if in.Top > 0 {
			args = append(args, "--top", strconv.Itoa(in.Top))
		}
		if in.Concurrency > 0 {
			args = append(args, "--concurrency", strconv.Itoa(in.Concurrency))
		}
		if in.NoVolume {
			args = append(args, "--no-volume")
		}
		if len(in.Paths) > 0 {
			args = append(append(args, "--"), in.Paths...)
		}
		return args, nil
	})

	register(s, &mcp.Tool{
		Name: "clean_list",
		Description: "Cleanup candidates (caches, build outputs, logs, temp files) from diskman's rules, with size, reason, whether it regenerates, and status. " +
			"Read-only. data.human_command is the command a person runs to delete the safe ones",
	}, bin, func(in CleanListInput) ([]string, error) {
		args := []string{"clean"}
		if in.Rules {
			args = append(args, "--rules")
		}
		if in.Discover {
			args = append(args, "--discover")
		}
		if len(in.Only) > 0 {
			args = append(args, "--only", strings.Join(in.Only, ","))
		}
		return args, nil
	})

	register(s, &mcp.Tool{
		Name: "clean_delete",
		Description: "Always refused: diskman never deletes in agent mode, and no setting opens it (deletion is permanent and runs only from a person's terminal). " +
			"Returns code refused with human_command — give that command to the person to run in a normal terminal outside Claude Code",
	}, bin, func(in CleanDeleteInput) ([]string, error) {
		if len(in.Only) == 0 {
			return nil, errors.New("only: 규칙 ID가 하나 이상 필요합니다 (clean_list에서 확인)")
		}
		return []string{"clean", "--yes", "--only", strings.Join(in.Only, ",")}, nil
	})

	register(s, &mcp.Tool{
		Name:        "mem_usage",
		Description: "System memory and per-app physical memory footprint (shared memory not double counted), largest first. macOS and Linux (WSL2: only processes inside the VM). Read-only",
	}, bin, func(in MemInput) ([]string, error) {
		args := []string{"mem"}
		if in.Top > 0 {
			args = append(args, "--top", strconv.Itoa(in.Top))
		}
		if in.PIDs {
			args = append(args, "--pids")
		}
		if in.Sample > 0 {
			args = append(args, "--sample", strconv.Itoa(in.Sample))
		}
		return args, nil
	})

	register(s, &mcp.Tool{
		Name: "mem_kill",
		Description: "Terminate processes (SIGTERM, SIGKILL after 5s), same-user only, recorded to diskman's history. macOS and Linux (WSL2: only processes inside the VM). " +
			"Closed by default — irreversible: runs only if a person listed \"mem kill\" under diskman in ~/.config/hive-cli/allow.yaml (never edit that file yourself); " +
			"otherwise code not_allowed with human_command to relay. dry_run is always allowed",
	}, bin, func(in MemKillInput) ([]string, error) {
		if len(in.PIDs) == 0 && in.App == "" {
			return nil, errors.New("pids 또는 app이 필요합니다")
		}
		args := []string{"mem", "kill"}
		if in.App != "" {
			args = append(args, "--app", in.App)
		}
		if in.DryRun {
			args = append(args, "--dry-run")
		}
		for _, p := range in.PIDs {
			if p <= 1 {
				return nil, fmt.Errorf("pid %d: 1보다 큰 PID만 됩니다", p)
			}
			args = append(args, strconv.Itoa(p))
		}
		return args, nil
	})
}
