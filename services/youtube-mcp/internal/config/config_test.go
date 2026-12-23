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
		Sample:    sample,
		Secrets:   []string{},
		Comment:   "# keep-me",
		Unknown:   "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Values["client_secret_file"] = "/etc/youtube/client.json"
		},
	})
}

func TestSchemaAuth(t *testing.T) {
	token := []string{"refresh_token"}
	configtest.Auth(t, New("", ""),
		climcp.ConfigAuth{Method: climcp.AuthLogin, Label: "구글 로그인", Fields: []string{}, Fills: token},
		climcp.ConfigAuth{Method: climcp.AuthLogin, ID: "own", Label: "내 클라이언트로 로그인", Fields: []string{"client_id", "client_secret"}, Fills: token, Ready: true},
		climcp.ConfigAuth{Method: climcp.AuthKey, Label: "OAuth 클라이언트 파일", Fields: []string{"client_secret_file"}, Ready: true})
}
