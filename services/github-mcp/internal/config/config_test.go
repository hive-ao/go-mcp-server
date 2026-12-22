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
  token: ghp_SECRET1
  host: https://ghe.example.com/
  timeout: 30
  profile: default
profiles:
  work:
    token: ghp_SECRET2
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:       func(path string) climcp.ConfigAdapter { return New("", path) },
		NewBin:    func(bin, path string) climcp.ConfigAdapter { return New(bin, path) },
		VerifyCmd: "api user",
		Sample:    sample,
		Secrets:   []string{"ghp_SECRET1", "ghp_SECRET2"},
		Comment:   "# keep-me",
		Unknown:   "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Values["host"] = "https://other.example.com/"
		},
		NewProfile: &climcp.ConfigProfile{Name: "ent", Values: map[string]string{"host": "https://ghe2.example.com/"}, Secrets: map[string]string{"token": "ghp_NEW"}},
		Bad:        func(p *climcp.ConfigProfile) { delete(p.Secrets, "token") },
	})
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""), climcp.KeyAuth("token"))
}
