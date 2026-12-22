// @author Seok Kyun. Choi.
// @since 2026-11-05
package config

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
	"github.com/hive-ao/go-mcp-server/pkg/climcp/configtest"
)

const sample = `# keep-me
default:
  bot_token: xoxb-SECRET1
  timeout: 30
profiles:
  work:
    bot_token: xoxb-SECRET2
output:
  format: json
`

func TestConfigContract(t *testing.T) {
	configtest.Run(t, configtest.Case{
		New:       func(path string) climcp.ConfigAdapter { return New("", path) },
		NewBin:    func(bin, path string) climcp.ConfigAdapter { return New(bin, path) },
		VerifyCmd: "channel list --limit 1",
		Sample:    sample,
		Secrets:   []string{"xoxb-SECRET1", "xoxb-SECRET2"},
		Comment:   "# keep-me",
		Unknown:   "format: json",
		Change: func(p *climcp.ConfigProfile) {
			p.Secrets["bot_token"] = "xoxb-CHANGED"
		},
		NewProfile: &climcp.ConfigProfile{Name: "ops", Values: map[string]string{}, Secrets: map[string]string{"bot_token": "xoxb-NEW"}},
		Bad:        func(p *climcp.ConfigProfile) { delete(p.Secrets, "bot_token") },
	})
}

// 릴리스 금지 문자열 검사(scripts/release/check-strings.sh)에 스키마 도움말이 걸리지 않아야 한다.
func TestSchemaHasNoTokenPattern(t *testing.T) {
	b, err := json.Marshal(New("", "").Schema())
	if err != nil {
		t.Fatal(err)
	}
	if re := regexp.MustCompile(`xox[abprs]-`); re.Match(b) {
		t.Fatalf("schema contains token-like pattern: %s", b)
	}
}

func TestSchemaAuth(t *testing.T) {
	configtest.Auth(t, New("", ""), climcp.KeyAuth("bot_token"))
}
