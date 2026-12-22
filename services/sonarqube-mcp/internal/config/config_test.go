// @author Seok Kyun. Choi.
// @since 2026-11-05
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp/configtest"
)

const sample = `# keep-me
default:
  url: http://localhost:9000
  token: sq_SECRET1
  timeout: 30
profiles:
  cloud:
    url: https://sonarcloud.io
    token: sq_SECRET2
    type: cloud
    organization: my-org
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:       func(path string) climcp.ConfigAdapter { return New("", path) },
		NewBin:    func(bin, path string) climcp.ConfigAdapter { return New(bin, path) },
		VerifyCmd: "project list",
		Sample:    sample,
		Secrets:   []string{"sq_SECRET1", "sq_SECRET2"},
		Comment:   "# keep-me",
		Unknown:   "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Values["organization"] = "other-org"
		},
		NewProfile: &climcp.ConfigProfile{Name: "dev", Values: map[string]string{"url": "http://dev:9000"}, Secrets: map[string]string{"token": "sq_NEW"}},
		Bad:        func(p *climcp.ConfigProfile) { delete(p.Secrets, "token") },
	})
}

func TestSonarRejectsUnknownType(t *testing.T) {
	a := New("", filepath.Join(t.TempDir(), "config.yaml"))
	st := climcp.ConfigState{Profiles: []climcp.ConfigProfile{{Name: "default", Values: map[string]string{"url": "http://x", "type": "bogus"}, Secrets: map[string]string{"token": "t"}}}}
	if _, err := a.Apply(st); err == nil {
		t.Fatal("type bogus가 받아들여졌다")
	}
}

func TestSonarDefaultStaysTheDefaultSection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	a := New("", path)
	st := climcp.ConfigState{Profiles: []climcp.ConfigProfile{
		{Name: "default", Values: map[string]string{"url": "http://x"}, Secrets: map[string]string{"token": "t1"}},
		{Name: "cloud", Default: true, Values: map[string]string{"url": "https://sonarcloud.io", "type": "cloud"}, Secrets: map[string]string{"token": "t2"}},
	}}
	if _, err := a.Apply(st); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if !strings.Contains(string(raw), "default:\n  url: http://x\n  token: t1") || strings.Contains(string(raw), "profile:") {
		t.Errorf("default 프로필은 default 섹션이어야 한다:\n%s", raw)
	}
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""), climcp.KeyAuth("token"))
}
