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
  host: db.example.internal
  port: 3306
  user: reader
  password: pw_SECRET1
  database: app
  timeout: 30
profiles:
  stage:
    host: stage-db.example.internal
    user: reader
    password: pw_SECRET2
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:       func(path string) climcp.ConfigAdapter { return New("", path) },
		NewBin:    func(bin, path string) climcp.ConfigAdapter { return New(bin, path) },
		VerifyCmd: "query --sql SELECT 1",
		Sample:    sample,
		Secrets:   []string{"pw_SECRET1", "pw_SECRET2"},
		Comment:   "# keep-me",
		Unknown:   "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Values["database"] = "other"
		},
		NewProfile: &climcp.ConfigProfile{Name: "dev", Values: map[string]string{"host": "dev-db", "user": "u"}, Secrets: map[string]string{"password": "pw_NEW"}},
		Bad:        func(p *climcp.ConfigProfile) { delete(p.Values, "host") },
	})
}

func TestNumbersStayNumbers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	a := New("", path)
	st := climcp.ConfigState{Profiles: []climcp.ConfigProfile{
		{Name: "default", Values: map[string]string{"host": "h", "user": "u", "port": "3307", "timeout": "10"}},
	}}
	if _, err := a.Apply(st); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if !strings.Contains(string(raw), "port: 3307") || !strings.Contains(string(raw), "timeout: 10") {
		t.Errorf("정수로 써야 한다:\n%s", raw)
	}
	st.Profiles[0].Values["port"] = "abc"
	if _, err := a.Apply(st); err == nil {
		t.Fatal("정수 아닌 포트가 받아들여졌다")
	}
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""), climcp.ConfigAuth{Method: climcp.AuthKey, Label: "계정·비밀번호", Fields: []string{"user", "password"}, Ready: true})
}
