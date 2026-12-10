// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// GeocodeInput is the input for the geocode tool.
type GeocodeInput struct {
	Name        string `json:"name" jsonschema:"place name. Use an English name or the full administrative name: Seoul or 서울특별시 work, the short 서울 returns nothing"`
	Count       int    `json:"count,omitempty" jsonschema:"number of candidates 1..100 (default 5)"`
	Language    string `json:"language,omitempty" jsonschema:"language of the names (ko, en ...; default: the configured language)"`
	CountryCode string `json:"country_code,omitempty" jsonschema:"narrow to one country, ISO-3166-1 alpha-2 (for example KR)"`
}

func registerGeocode(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name: "geocode",
		Description: "Find coordinates and time zone for a place name, with several candidates. Only needed to pick between same-named places or to get coordinates — forecast, air and history already take `place` directly. " +
			"Use an English name or the full administrative name (Seoul, 서울특별시); the short 서울 returns not_found." + attribution,
	}, bin, func(in GeocodeInput) (call, error) {
		name, err := query(in.Name)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		f.num("count", in.Count)
		f.str("language", in.Language)
		f.str("country-code", in.CountryCode)
		return call{args: append([]string{"geocode"}, f...), positional: []string{name}}, nil
	})
}
