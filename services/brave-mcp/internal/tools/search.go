// @author Seok Kyun. Choi.
// @since 2026-12-10
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// SearchInput holds the inputs shared by the web, news and video searches.
type SearchInput struct {
	Query      string `json:"query" jsonschema:"search query. Brave operators work (\"exact phrase\", -exclude, site:example.com)"`
	Count      int    `json:"count,omitempty" jsonschema:"number of results (default: the API's default)"`
	Offset     int    `json:"offset,omitempty" jsonschema:"page number, starting at 0 (the API allows at most 9)"`
	Country    string `json:"country,omitempty" jsonschema:"country code of the results (KR, US, ALL ...). Default: the configured country"`
	SearchLang string `json:"search_lang,omitempty" jsonschema:"language of the results (ko, en ...). Default: the configured search language"`
	UILang     string `json:"ui_lang,omitempty" jsonschema:"language of the response's UI strings (ko-KR, en-US ...)"`
	SafeSearch string `json:"safesearch,omitempty" jsonschema:"off, moderate or strict"`
	Freshness  string `json:"freshness,omitempty" jsonschema:"only results of the last day (pd), week (pw), month (pm), year (py), or a range YYYY-MM-DDtoYYYY-MM-DD"`
	Spellcheck *bool  `json:"spellcheck,omitempty" jsonschema:"correct the query's spelling (default true; false keeps the query as written)"`
}

func (in SearchInput) apply(f *flags) {
	f.num("count", in.Count)
	f.num("offset", in.Offset)
	f.str("country", in.Country)
	f.str("search-lang", in.SearchLang)
	f.str("ui-lang", in.UILang)
	f.str("safesearch", in.SafeSearch)
	f.str("freshness", in.Freshness)
	f.opt("spellcheck", in.Spellcheck)
}

// WebSearchInput is the input for the web_search tool.
type WebSearchInput struct {
	SearchInput
	ResultFilter  string `json:"result_filter,omitempty" jsonschema:"comma-separated result kinds to return (web,news,videos,discussions,faq,infobox,locations ...). Default: all kinds the API sends"`
	Goggles       string `json:"goggles,omitempty" jsonschema:"Goggles URL or definition that re-ranks the results"`
	Units         string `json:"units,omitempty" jsonschema:"metric or imperial"`
	ExtraSnippets bool   `json:"extra_snippets,omitempty" jsonschema:"add extra excerpts to each result (only if the plan allows it)"`
	Summary       bool   `json:"summary,omitempty" jsonschema:"also return a summarizer_key for the summarize tool (only if the plan allows it)"`
}

// NewsSearchInput is the input for the news_search tool.
type NewsSearchInput struct {
	SearchInput
	ExtraSnippets bool `json:"extra_snippets,omitempty" jsonschema:"add extra excerpts to each result (only if the plan allows it)"`
}

// ImageSearchInput is the input for the image_search tool. The images API
// takes neither a page offset, a UI language nor a freshness.
type ImageSearchInput struct {
	Query      string `json:"query" jsonschema:"search query"`
	Count      int    `json:"count,omitempty" jsonschema:"number of results (the API allows at most 200)"`
	Country    string `json:"country,omitempty" jsonschema:"country code of the results (KR, US, ALL ...)"`
	SearchLang string `json:"search_lang,omitempty" jsonschema:"language of the results (ko, en ...)"`
	SafeSearch string `json:"safesearch,omitempty" jsonschema:"off or strict (moderate is not accepted). The API default is strict"`
	Spellcheck *bool  `json:"spellcheck,omitempty" jsonschema:"correct the query's spelling (default true)"`
}

const rateLimitNote = " The result's rate_limit shows the plan's remaining calls; a 429 comes back as a quota error (retry later or check the plan)."

func registerSearch(s *mcp.Server, bin string) {
	register(s, &mcp.Tool{
		Name:        "web_search",
		Description: "Brave web search (web/search). Returns web results and, unless filtered, news and video blocks, with the corrected query." + rateLimitNote,
	}, bin, func(in WebSearchInput) (call, error) {
		q, err := query(in.Query)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		in.apply(&f)
		f.str("result-filter", in.ResultFilter)
		f.str("goggles", in.Goggles)
		f.str("units", in.Units)
		f.on("extra-snippets", in.ExtraSnippets)
		f.on("summary", in.Summary)
		return call{args: append([]string{"web"}, f...), positional: []string{q}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "news_search",
		Description: "Brave news search (news/search); up to 50 results." + rateLimitNote,
	}, bin, func(in NewsSearchInput) (call, error) {
		q, err := query(in.Query)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		in.apply(&f)
		f.on("extra-snippets", in.ExtraSnippets)
		return call{args: append([]string{"news"}, f...), positional: []string{q}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "image_search",
		Description: "Brave image search (images/search); up to 200 results." + rateLimitNote,
	}, bin, func(in ImageSearchInput) (call, error) {
		q, err := query(in.Query)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		f.num("count", in.Count)
		f.str("country", in.Country)
		f.str("search-lang", in.SearchLang)
		f.str("safesearch", in.SafeSearch)
		f.opt("spellcheck", in.Spellcheck)
		return call{args: append([]string{"images"}, f...), positional: []string{q}}, nil
	})

	register(s, &mcp.Tool{
		Name:        "video_search",
		Description: "Brave video search (videos/search); up to 50 results." + rateLimitNote,
	}, bin, func(in SearchInput) (call, error) {
		q, err := query(in.Query)
		if err != nil {
			return call{}, err
		}
		f := flags{}
		in.apply(&f)
		return call{args: append([]string{"videos"}, f...), positional: []string{q}}, nil
	})
}
