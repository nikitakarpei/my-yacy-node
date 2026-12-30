// Package corpustext is the source plugin that searches the crawled pages through the HTTP search
// of corpustext.
package corpustext

import (
	"encoding/json"
	"strconv"

	"github.com/nikitakarpei/yacy-rwi-node/searchdocument"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
)

type CorpusText struct{}

func (CorpusText) ConfigurationFailureOf(configuration sourcecontract.Configuration) string {
	if len(configuration.Settings) > 0 {
		return "corpustext has no settings"
	}
	return ""
}

func (CorpusText) NextRequestsFor(progress sourcecontract.SearchProgress) []sourcecontract.Request {
	if len(progress.Answers) > 0 {
		return nil
	}
	return []sourcecontract.Request{{
		Method: sourcecontract.GetMethod,
		Path:   searchdocument.SearchPath,
		Query:  searchFormOf(progress),
	}}
}

func searchFormOf(progress sourcecontract.SearchProgress) map[string][]string {
	form := map[string][]string{
		searchdocument.SearchQueryParam: {progress.Search.Text()},
		searchdocument.LanguageParam:    {progress.Search.Language},
		searchdocument.LimitParam:       {strconv.Itoa(progress.ResultLimit)},
	}
	if progress.Search.Site != "" {
		form[searchdocument.SiteParam] = []string{progress.Search.Site}
	}
	return form
}

func (CorpusText) FindingsFrom(progress sourcecontract.SearchProgress) sourcecontract.Findings {
	answer := progress.Answers[0][0]
	if failure := answer.Failure(); failure != "" {
		return sourcecontract.Findings{Failure: failure}
	}
	var matches searchdocument.PageMatches
	if err := json.Unmarshal(answer.Body, &matches); err != nil {
		return sourcecontract.Findings{Failure: err.Error()}
	}
	return sourcecontract.Findings{Results: resultsOf(matches)}
}

func resultsOf(matches searchdocument.PageMatches) []sourcecontract.Result {
	results := make([]sourcecontract.Result, 0, len(matches.Matches))
	for _, match := range matches.Matches {
		results = append(results, sourcecontract.Result{
			Title:   match.Title,
			URL:     match.URL,
			Snippet: match.Snippet,
		})
	}
	return results
}
