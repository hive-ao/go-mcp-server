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
  profile: prod
profiles:
  prod:
    access_key_id: AKIA_SECRET1
    secret_access_key: SK_SECRET1
    region: ap-northeast-2
  dev:
    access_key_id: AKIA_SECRET2
    secret_access_key: SK_SECRET2
    extra_key: keep
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:       func(path string) climcp.ConfigAdapter { return New("", path) },
		NewBin:    func(bin, path string) climcp.ConfigAdapter { return New(bin, path) },
		VerifyCmd: "whoami",
		Sample:    sample,
		Secrets:   []string{"AKIA_SECRET1", "SK_SECRET1", "AKIA_SECRET2", "SK_SECRET2"},
		Comment:   "# keep-me",
		Unknown:   "extra_key: keep",
		Change: func(p *climcp.ConfigProfile) {
			p.Values["region"] = "us-east-1"
		},
		NewProfile: &climcp.ConfigProfile{Name: "stage", Values: map[string]string{"region": "eu-west-1"}, Secrets: map[string]string{"access_key_id": "AKIA_NEW", "secret_access_key": "SK_NEW"}},
		Bad:        func(p *climcp.ConfigProfile) { delete(p.Secrets, "secret_access_key") },
	})
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""), climcp.KeyAuth("access_key_id", "secret_access_key"))
}
