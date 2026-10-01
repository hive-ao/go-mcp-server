module github.com/hive-ao/go-mcp-server/services/github-poll-mcp

go 1.25.0

require (
	github.com/google/go-github/v69 v69.2.0
	github.com/modelcontextprotocol/go-sdk v1.6.1
	github.com/hive-ao/go-mcp-server/pkg/eventmcp v0.0.0
	github.com/hive-ao/go-integrations-sdk/pkg/github v0.7.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/google/go-querystring v1.1.0 // indirect
	github.com/google/jsonschema-go v0.4.3 // indirect
	github.com/segmentio/asm v1.1.3 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	go.etcd.io/bbolt v1.3.11 // indirect
	golang.org/x/crypto v0.54.0 // indirect
	golang.org/x/oauth2 v0.35.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
)

replace github.com/hive-ao/go-mcp-server/pkg/eventmcp => ../../pkg/eventmcp
