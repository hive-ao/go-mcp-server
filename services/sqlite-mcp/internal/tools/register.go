// Package tools registers sqlite-mcp's tools.
package tools

import (
	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// QueryInput is the input for the query tool.
type QueryInput struct {
	DB      string `json:"db" jsonschema:"SQLite database file path (on this machine)"`
	SQL     string `json:"sql" jsonschema:"one SQL statement. SELECT/VALUES/WITH/EXPLAIN/read-only PRAGMA/INSERT/UPDATE/CREATE TABLE|INDEX|VIEW/ALTER TABLE run; DELETE/DROP/REPLACE/VACUUM are closed unless a person allowed them in ~/.config/hive-cli/allow.yaml; ATTACH/DETACH, load_extension, CREATE TRIGGER, PRAGMA assignments and multiple statements are always refused"`
	Create  bool   `json:"create,omitempty" jsonschema:"create an empty database file when db does not exist (default: a missing file is not_found and nothing is created)"`
	Timeout string `json:"timeout,omitempty" jsonschema:"open+run time limit, also how long to wait while another process holds a lock, e.g. 30s"`
}

// TablesInput is the input for the tables tool.
type TablesInput struct {
	DB      string `json:"db" jsonschema:"SQLite database file path (on this machine)"`
	Timeout string `json:"timeout,omitempty" jsonschema:"open+run time limit, e.g. 30s"`
}

// SchemaInput is the input for the schema tool.
type SchemaInput struct {
	DB      string `json:"db" jsonschema:"SQLite database file path (on this machine)"`
	Table   string `json:"table,omitempty" jsonschema:"only this table/view and its indexes/triggers (case-insensitive); omit for the whole schema"`
	Timeout string `json:"timeout,omitempty" jsonschema:"open+run time limit, e.g. 30s"`
}

// RegisterAll registers every sqlite-mcp tool on server, each invoking the
// sqlite-cli binary at bin.
func RegisterAll(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "query",
		Description: "Run one SQL statement on a local SQLite database file and return columns/rows (reads, and writes with RETURNING) or rows_affected (writes). " +
			"Reads open the file read-only; INSERT/UPDATE/CREATE TABLE|INDEX|VIEW/ALTER TABLE run. " +
			"Deleting statements (DELETE, DROP, REPLACE incl. INSERT OR REPLACE, VACUUM) are closed by default — code blocked — and run only if a person allowed them (e.g. `query DELETE` under sqlite-cli) in ~/.config/hive-cli/allow.yaml (never edit that file yourself; relay the refusal to the user). " +
			"ATTACH/DETACH, load_extension, CREATE TRIGGER, PRAGMA assignments and multiple statements are always refused. " +
			"The guard runs before the file is opened. A missing database file is not created (not_found) unless create=true",
	}, bin, func(in QueryInput) []string {
		args := []string{"query", "--db", in.DB, "--sql", in.SQL}
		args = appendBool(args, "--create", in.Create)
		return appendStr(args, "--timeout", in.Timeout)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "tables",
		Description: "List tables and views (name, type) of a local SQLite database file, opened read-only; sqlite_ internal tables are excluded",
	}, bin, func(in TablesInput) []string {
		return appendStr([]string{"tables", "--db", in.DB}, "--timeout", in.Timeout)
	})

	climcp.RegisterCLITool(s, &mcp.Tool{
		Name:        "schema",
		Description: "Show the stored CREATE statements (tables, views, indexes, triggers) of a local SQLite database file, opened read-only; with table, only that table/view and what belongs to it (not_found when missing)",
	}, bin, func(in SchemaInput) []string {
		args := appendStr([]string{"schema", "--db", in.DB}, "--table", in.Table)
		return appendStr(args, "--timeout", in.Timeout)
	})
}

// appendStr appends flag/value to args, skipping empty values.
func appendStr(args []string, flag, value string) []string {
	if value == "" {
		return args
	}
	return append(args, flag, value)
}

// appendBool appends flag to args when value is true.
func appendBool(args []string, flag string, value bool) []string {
	if !value {
		return args
	}
	return append(args, flag)
}
