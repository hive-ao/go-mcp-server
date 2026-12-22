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
  host: https://gitlab.example.com
  token: tok_SECRET1
  timeout: 30
profiles:
  work:
    host: https://work.example.com
    token: tok_SECRET2
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:       func(path string) climcp.ConfigAdapter { return New("", path) },
		NewBin:    func(bin, path string) climcp.ConfigAdapter { return New(bin, path) },
		VerifyCmd: "group list --per-page 1",
		Sample:    sample,
		Secrets:   []string{"tok_SECRET1", "tok_SECRET2"},
		Comment:   "# keep-me",
		Unknown:   "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Values["host"] = "https://other.example.com"
			p.Secrets["token"] = "tok_CHANGED"
		},
		NewProfile: &climcp.ConfigProfile{Name: "home", Values: map[string]string{"host": "https://home.example.com"}, Secrets: map[string]string{"token": "tok_NEW"}},
		Bad:        func(p *climcp.ConfigProfile) { delete(p.Secrets, "token") },
	})
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""), climcp.KeyAuth("token"))
}
