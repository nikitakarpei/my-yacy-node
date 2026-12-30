package manticore

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/nikitakarpei/yacy-rwi-node/corpustext/internal/hitsreply"
	"github.com/nikitakarpei/yacy-rwi-node/corpustext/internal/languageindex"
	"github.com/nikitakarpei/yacy-rwi-node/corpustext/internal/textsearch"
	"github.com/nikitakarpei/yacy-rwi-node/searchdocument"
)

const (
	wordsAroundMatch = 25

	pageOfTheSite = "page_of_the_site"
)

type Matcher struct {
	target string
	table  string
	client *http.Client
}

func NewMatcher(
	endpoint string,
	tables languageindex.LanguageIndexes,
	client *http.Client,
) *Matcher {
	return &Matcher{
		target: strings.TrimRight(endpoint, "/") + "/search",
		table:  tables.Prefix(),
		client: client,
	}
}

func (matcher *Matcher) MatchesFor(
	ctx context.Context,
	search textsearch.Search,
) ([]searchdocument.PageMatch, error) {
	body, err := json.Marshal(matcher.searchRequestFor(search))
	if err != nil {
		return nil, fmt.Errorf("marshal search request: %w", err)
	}
	return hitsreply.PageMatchesFor(ctx, matcher.client, matcher.target, body)
}

type searchRequest struct {
	Table       string            `json:"table"`
	Offset      int               `json:"offset"`
	Limit       int               `json:"limit"`
	Query       map[string]any    `json:"query"`
	Expressions map[string]string `json:"expressions,omitempty"`
	Options     map[string]any    `json:"options"`
	Highlight   map[string]any    `json:"highlight"`
	Source      []string          `json:"_source"`
}

func (matcher *Matcher) searchRequestFor(search textsearch.Search) searchRequest {
	return searchRequest{
		Table:       matcher.table,
		Offset:      search.Offset,
		Limit:       search.Limit,
		Query:       queryFor(search),
		Expressions: expressionsFor(search),
		Options: map[string]any{
			"field_weights": map[string]int{
				"title":          textsearch.TitleWeight,
				"content":        textsearch.ContentWeight,
				"auxiliary_text": textsearch.AuxiliaryTextWeight,
			},
		},
		Highlight: map[string]any{
			"fields":           []string{"content"},
			"before_match":     "",
			"after_match":      "",
			"limit":            textsearch.SnippetLength,
			"around":           wordsAroundMatch,
			"passage_boundary": "sentence",
			"limit_passages":   1,
			"weight_order":     true,
		},
		Source: []string{"title", "url"},
	}
}

func queryFor(search textsearch.Search) map[string]any {
	everyWord := map[string]any{
		"match": map[string]any{
			"title,content,auxiliary_text": map[string]any{
				"query":    search.Query,
				"operator": "and",
			},
		},
	}
	filters := filtersFor(search)
	if len(filters) == 0 {
		return everyWord
	}
	return map[string]any{
		"bool": map[string]any{"must": append([]any{everyWord}, filters...)},
	}
}

func filtersFor(search textsearch.Search) []any {
	var filters []any
	if search.Language != "" {
		filters = append(filters, map[string]any{
			"equals": map[string]any{"language": search.Language},
		})
	}
	if search.HasSite() {
		filters = append(filters, map[string]any{"equals": map[string]any{pageOfTheSite: 1}})
	}
	return filters
}

func expressionsFor(search textsearch.Search) map[string]string {
	if !search.HasSite() {
		return nil
	}
	return map[string]string{
		pageOfTheSite: "REGEX(url, '^" + escapedInString(search.Site.URLPattern()) + "$')",
	}
}

func escapedInString(text string) string {
	return strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(text)
}
