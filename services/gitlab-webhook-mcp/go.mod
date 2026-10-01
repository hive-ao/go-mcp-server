module github.com/hive-ao/go-mcp-server/services/gitlab-webhook-mcp

go 1.25.0

require (
	github.com/modelcontextprotocol/go-sdk v1.6.1
	github.com/hive-ao/go-mcp-server/pkg/eventmcp v0.0.0
	github.com/xanzy/go-gitlab v0.108.0
	github.com/hive-ao/go-integrations-sdk/pkg/gitlab v0.11.1
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/google/go-querystring v1.1.0 // indirect
	github.com/google/jsonschema-go v0.4.3 // indirect
	github.com/hashicorp/go-cleanhttp v0.5.2 // indirect
	github.com/hashicorp/go-retryablehttp v0.7.7 // indirect
	github.com/segmentio/asm v1.1.3 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	go.etcd.io/bbolt v1.3.11 // indirect
	golang.org/x/oauth2 v0.35.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/time v0.3.0 // indirect
)

replace github.com/hive-ao/go-mcp-server/pkg/eventmcp => ../../pkg/eventmcp
