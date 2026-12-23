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
  credentials_file: ~/.ga4-cli/key.json
  default_property: "123456789"
  timeout: 30
profiles:
  work:
    default_property: "987654321"
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:       func(path string) climcp.ConfigAdapter { return New("", path) },
		NewBin:    func(bin, path string) climcp.ConfigAdapter { return New(bin, path) },
		VerifyCmd: "account summaries",
		Sample:    sample,
		Secrets:   []string{},
		Comment:   "# keep-me",
		Unknown:   "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Values["default_property"] = "555"
		},
		NewProfile: &climcp.ConfigProfile{Name: "extra", Values: map[string]string{"default_property": "42"}},
	})
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""),
		climcp.ConfigAuth{Method: climcp.AuthLogin, Label: "구글 로그인", Fields: []string{}, Fills: []string{"refresh_token"}},
		climcp.ConfigAuth{Method: climcp.AuthKey, Label: "서비스 계정 키", Fields: []string{"credentials_file"}, Ready: true})
}
