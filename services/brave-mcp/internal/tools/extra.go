// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import (
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// SuggestInput is the input for the suggest tool.
type SuggestInput struct {
	Query   string `json:"query" jsonschema:"the start of a query to complete"`
	Count   int    `json:"count,omitempty" jsonschema:"number of suggestions (the API allows at most 20)"`
	Country string `json:"country,omitempty" jsonschema:"country code (KR, US ...)"`
	Lang    string `json:"lang,omitempty" jsonschema:"language (ko, en ...)"`
	Rich    bool   `json:"rich,omitempty" jsonschema:"also return entity details (only if the plan allows it)"`
}

// SpellcheckInput is the input for the spellcheck tool.
type SpellcheckInput struct {
	Query   string `json:"query" jsonschema:"the query to correct"`
	Country string `json:"country,omitempty" jsonschema:"country code (KR, US ...)"`
	Lang    string `json:"lang,omitempty" jsonschema:"language (ko, en ...)"`
}

// SummarizeInput is the input for the summarize tool. Exactly one of query
// and key is given.
type SummarizeInput struct {
	Query      string `json:"query,omitempty" jsonschema:"search query to summarize; runs a web search for the summarizer key first"`
	Key        string `json:"key,omitempty" jsonschema:"summarizer_key already returned by web_search (summary=true); use instead of query"`
	EntityInfo bool   `json:"entity_info,omitempty" jsonschema:"include entity information"`
	Country    string `json:"country,omitempty" jsonschema:"country code (query only)"`
	SearchLang string `json:"search_lang,omitempty" jsonschema:"search language (query only)"`
	UILang     string `json:"ui_lang,omitempty" jsonschema:"UI language (query only)"`
	SafeSearch string `json:"safesearch,omitempty" jsonschema:"off, moderate or strict (query only)"`
	Freshness  string `json:"freshness,omitempty" jsonschema:"pd, pw, pm, py or a range (query only)"`
}

// LocalInput is the input for local_pois and local_descriptions.
type LocalInput struct {
	IDs []string `json:"ids" jsonschema:"place ids from a web_search result_filter=locations result (1 to 20)"`
}

func registerExtra(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "suggest",
		Description: "Brave query autocomplete (suggest/search)." + rateLimitNote,
	}, bin, func(in SuggestInput) (call, error) {
		q, err := query(in.Query)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		f.num("count", in.Count)
		f.str("country", in.Country)
		f.str("lang", in.Lang)
		f.on("rich", in.Rich)
		return call{args: append([]string{"suggest"}, f...), positional: []string{q}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "spellcheck",
		Description: "Brave spelling correction of a query (spellcheck/search)." + rateLimitNote,
	}, bin, func(in SpellcheckInput) (call, error) {
		q, err := query(in.Query)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		f.str("country", in.Country)
		f.str("lang", in.Lang)
		return call{args: append([]string{"spellcheck"}, f...), positional: []string{q}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "summarize",
		Description: "AI summary of a search (summarizer/search). Give query (searches first) or key (from web_search summary=true). Only if the plan allows it; otherwise an auth or invalid_argument error says so." + rateLimitNote,
	}, bin, func(in SummarizeInput) (call, error) {
		q, key := strings.TrimSpace(in.Query), strings.TrimSpace(in.Key)
		switch {
		case q == "" && key == "":
			return call{}, errors.New("query나 key 중 하나가 필요합니다")
		case q != "" && key != "":
			return call{}, errors.New("query와 key를 함께 쓸 수 없습니다")
		}
		f := flags{}
		f.str("key", key)
		f.on("entity-info", in.EntityInfo)
		f.str("country", in.Country)
		f.str("search-lang", in.SearchLang)
		f.str("ui-lang", in.UILang)
		f.str("safesearch", in.SafeSearch)
		f.str("freshness", in.Freshness)
		c := call{args: append([]string{"summarize"}, f...)}
		if q != "" {
			c.positional = []string{q}
		}
		return c, nil
	})

	local := func(name, sub, desc string) {
		register(s, &mcp.Tool{
			Name:        name,
			Description: desc + " Only if the plan allows it; the result is the API's raw JSON." + rateLimitNote,
		}, bin, func(in LocalInput) (call, error) {
			if n := len(in.IDs); n < 1 || n > 20 {
				return call{}, fmt.Errorf("ids는 1~20개여야 합니다 (%d개)", n)
			}
			for _, id := range in.IDs {
				if strings.TrimSpace(id) == "" {
					return call{}, errors.New("ids에 빈 값이 있습니다")
				}
			}
			return call{args: []string{"local", sub}, positional: in.IDs}, nil
		})
	}
	local("local_pois", "pois", "Details of local places by id (local/pois).")
	local("local_descriptions", "descriptions", "Descriptions of local places by id (local/descriptions).")
}
