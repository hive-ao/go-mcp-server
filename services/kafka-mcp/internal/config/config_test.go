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
  bootstrap_servers:
    - "a:9092"
    - "b:9092"
  client_id: c1
  timeout: 30
profiles:
  prod:
    bootstrap_servers:
      - "p:9092"
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:       func(path string) climcp.ConfigAdapter { return New("", path) },
		NewBin:    func(bin, path string) climcp.ConfigAdapter { return New(bin, path) },
		VerifyCmd: "cluster info",
		Sample:    sample,
		Secrets:   []string{},
		Comment:   "# keep-me",
		Unknown:   "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Values["bootstrap_servers"] = "x:9092, y:9092,z:9092"
		},
		NewProfile: &climcp.ConfigProfile{Name: "stage", Values: map[string]string{"bootstrap_servers": "s:9092"}},
		Bad:        func(p *climcp.ConfigProfile) { p.Values["bootstrap_servers"] = "" },
	})
}

func TestKafkaServersAreAYAMLList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	a := New("", path)
	st := climcp.ConfigState{Profiles: []climcp.ConfigProfile{{Name: "default", Default: true, Values: map[string]string{"bootstrap_servers": "a:9092, b:9092"}}}}
	if _, err := a.Apply(st); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if !strings.Contains(string(raw), "bootstrap_servers:\n    - a:9092\n    - b:9092") {
		t.Errorf("목록으로 쓰여야 한다:\n%s", raw)
	}
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""))
}
