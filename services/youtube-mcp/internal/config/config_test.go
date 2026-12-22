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
  client_secret_file: ~/.youtube-cli/client_secret.json
  profile: main
  timeout: 30
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:       func(path string) climcp.ConfigAdapter { return New("", path) },
		NewBin:    func(bin, path string) climcp.ConfigAdapter { return New(bin, path) },
		VerifyCmd: "channel view",
		Flat:      true,
		Sample:    sample,
		Secrets:   []string{},
		Comment:   "# keep-me",
		Unknown:   "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Values["profile"] = "brand"
		},
	})
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""), climcp.ConfigAuth{Method: climcp.AuthKey, Label: "OAuth 클라이언트 파일", Fields: []string{"client_secret_file"}, Ready: true})
}
