// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// APIInput is the input for the api tool.
type APIInput struct {
	Path   string            `json:"path" jsonschema:"API path (for example v1/forecast, v1/marine, v1/flood, v1/elevation); the path picks the Open-Meteo API family"`
	Method string            `json:"method,omitempty" jsonschema:"HTTP method, default GET. POST, PUT and PATCH are closed unless the person listed them in ~/.config/hive-cli/allow.yaml (api POST ...); DELETE is never allowed"`
	Fields map[string]string `json:"fields,omitempty" jsonschema:"query string parameters as key/value pairs (for example latitude, longitude, hourly)"`
	Body   string            `json:"body,omitempty" jsonschema:"request body as JSON text; only for POST, PUT and PATCH"`
}

func registerAPI(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name: "api",
		Description: "Call any Open-Meteo API path (marine, flood, elevation ...) and return the response as is, wrapped with an attribution field. GET and HEAD run directly. POST, PUT and PATCH are closed by default — they run only if the person listed them in ~/.config/hive-cli/allow.yaml; DELETE is never allowed. " +
			"Open-Meteo has no write endpoints, so use forecast, air, history and geocode first. The request needs explicit latitude/longitude fields; there is no place lookup here.",
	}, bin, func(in APIInput) (call, error) {
		path := strings.TrimSpace(in.Path)
		if path == "" {
			return call{}, errors.New("path가 비어 있습니다")
		}
		f := flags{}
		f.str("method", strings.ToUpper(in.Method))
		f.fields(in.Fields)
		return call{args: append([]string{"api"}, f...), positional: []string{path}, body: []byte(in.Body)}, nil
	})
}
