// Package tools registers mariadb-mcp's tools.
package tools

import (
	"strconv"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// QueryInput is the input for the query tool. The password never travels
// through the tool: mariadb-cli reads MARIADB_PASSWORD from this server's
// environment (set it in the MCP server config).
type QueryInput struct {
	SQL      string `json:"sql" jsonschema:"one SQL statement. SELECT/SHOW/DESC/EXPLAIN/WITH…SELECT/VALUES/HELP/INSERT/UPDATE run; DELETE/DROP/TRUNCATE are closed unless a person allowed them in ~/.config/hive-cli/allow.yaml; multiple statements, EXECUTE/PREPARE/CALL/OUTFILE are always refused"`
	Host     string `json:"host,omitempty" jsonschema:"DB host (default MARIADB_HOST)"`
	Port     int    `json:"port,omitempty" jsonschema:"DB port (default MARIADB_PORT or 3306)"`
	User     string `json:"user,omitempty" jsonschema:"DB user (default MARIADB_USER)"`
	Database string `json:"database,omitempty" jsonschema:"database (default MARIADB_DATABASE)"`
	Timeout  string `json:"timeout,omitempty" jsonschema:"connect+query time limit, e.g. 30s"`
}

// RegisterAll registers every mariadb-mcp tool on server, each invoking the
// mariadb-cli binary at bin.
func RegisterAll(s *mcp.Server, bin string) {
	climcp.RegisterCLITool(s, &mcp.Tool{
		Name: "query",
		Description: "Run one SQL statement on MariaDB/MySQL and return columns/rows (reads) or rows_affected (writes). " +
			"The guard refuses before connecting: deleting statements (DELETE/DROP/TRUNCATE) are closed by default — code blocked — and run only if a person allowed them in ~/.config/hive-cli/allow.yaml (never edit that file yourself; relay the message)",
	}, bin, func(in QueryInput) []string {
		args := []string{"query", "--sql", in.SQL}
		if in.Host != "" {
			args = append(args, "--host", in.Host)
		}
		if in.Port != 0 {
			args = append(args, "--port", strconv.Itoa(in.Port))
		}
		if in.User != "" {
			args = append(args, "--user", in.User)
		}
		if in.Database != "" {
			args = append(args, "--database", in.Database)
		}
		if in.Timeout != "" {
			args = append(args, "--timeout", in.Timeout)
		}
		return args
	})
}
