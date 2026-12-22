// @author Seok Kyun. Choi.
// @since 2026-12-22
package configtest

import (
	"testing"

	"github.com/hive-ao/go-mcp-server/pkg/climcp"
)

func TestCheckAuth(t *testing.T) {
	s := climcp.ConfigSchema{Fields: []climcp.ConfigField{{Key: "host", Kind: "text"}, {Key: "token", Kind: "secret"}}}
	for name, c := range map[string]struct {
		auth []climcp.ConfigAuth
		bad  int
	}{
		"올바름":         {[]climcp.ConfigAuth{{Method: climcp.AuthLogin, Fills: []string{"token"}}, climcp.KeyAuth("host", "token")}, 0},
		"모르는 칸":       {[]climcp.ConfigAuth{climcp.KeyAuth("nope")}, 1},
		"비밀 아닌 fills": {[]climcp.ConfigAuth{{Method: climcp.AuthLogin, Fills: []string{"host"}}}, 1},
		"모르는 fills":   {[]climcp.ConfigAuth{{Method: climcp.AuthLogin, Fills: []string{"nope"}}}, 1},
		"모르는 method":  {[]climcp.ConfigAuth{{Method: "oauth"}}, 1},
		"구분 안 됨":      {[]climcp.ConfigAuth{climcp.KeyAuth("token"), climcp.KeyAuth("host")}, 1},
	} {
		s.Auth = c.auth
		if got := CheckAuth(s); len(got) != c.bad {
			t.Errorf("%s: %v", name, got)
		}
	}
}
