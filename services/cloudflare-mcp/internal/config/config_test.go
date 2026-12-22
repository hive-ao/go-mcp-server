// @author Seok Kyun. Choi.
// @since 2026-11-05
package config

import (
	"testing"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp/configtest"
)

const sample = `# keep-me
default:
  profile: default
  timeout: 30
profiles:
  default:
    api_token: cf_SECRET1
    account_id: acc1
  work:
    api_token: cf_SECRET2
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:       func(path string) climcp.ConfigAdapter { return New("", path) },
		NewBin:    func(bin, path string) climcp.ConfigAdapter { return New(bin, path) },
		VerifyCmd: "zone list",
		Sample:    sample,
		Secrets:   []string{"cf_SECRET1", "cf_SECRET2"},
		Comment:   "# keep-me",
		Unknown:   "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Secrets["api_token"] = "cf_CHANGED"
		},
		NewProfile: &climcp.ConfigProfile{Name: "ops", Values: map[string]string{}, Secrets: map[string]string{"api_token": "cf_NEW"}},
		Bad:        func(p *climcp.ConfigProfile) { delete(p.Secrets, "api_token") },
	})
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""), climcp.KeyAuth("api_token"))
}
