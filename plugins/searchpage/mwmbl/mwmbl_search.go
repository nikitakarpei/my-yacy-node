// Package mwmbl is the source plugin that searches the web through the Mwmbl search API. Mwmbl
// answers a search with all its results at once. It does not tell the language of a page, so a
// search in one language gets no results from it.
package mwmbl

import (
	"encoding/json"
	"strings"

	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
)

const (
	searchPath = "/api/v2/search/"
	fieldQuery = "q"
)

type MwmblSearch struct{}

type resultPageWireForm struct {
	Results []struct {
		URL     string `json:"url"`
		Title   string `json:"title"`
		Content string `json:"content"`
	} `json:"results"`
}

type failureWireForm struct {
	Detail string `json:"detail"`
}

func (MwmblSearch) ConfigurationFailureOf(configuration sourcecontract.Configuration) string {
	if len(configuration.Settings) > 0 {
		return "mwmbl has no settings"
	}
	return ""
}

func (MwmblSearch) NextRequestsFor(
	progress sourcecontract.SearchProgress,
) []sourcecontract.Request {
	if len(progress.Answers) > 0 || progress.Search.Language != "" {
		return nil
	}
	return []sourcecontract.Request{{
		Method: sourcecontract.GetMethod,
		Path:   searchPath,
		Query:  map[string][]string{fieldQuery: {progress.Search.Text()}},
	}}
}

func (MwmblSearch) FindingsFrom(progress sourcecontract.SearchProgress) sourcecontract.Findings {
	if len(progress.Answers) == 0 {
		return sourcecontract.Findings{}
	}
	answer := progress.Answers[0][0]
	if failure := answer.Failure(); failure != "" {
		return sourcecontract.Findings{
			Failure: strings.TrimSpace(failure + " " + failureDetailOf(answer)),
		}
	}
	var resultPage resultPageWireForm
	if err := json.Unmarshal(answer.Body, &resultPage); err != nil {
		return sourcecontract.Findings{Failure: err.Error()}
	}
	return sourcecontract.Findings{Results: resultsOf(resultPage)}
}

func failureDetailOf(answer sourcecontract.Answer) string {
	var failure failureWireForm
	_ = json.Unmarshal(answer.Body, &failure)
	return failure.Detail
}

func resultsOf(resultPage resultPageWireForm) []sourcecontract.Result {
	results := make([]sourcecontract.Result, 0, len(resultPage.Results))
	for _, result := range resultPage.Results {
		results = append(results, sourcecontract.Result{
			Title:   result.Title,
			URL:     result.URL,
			Snippet: result.Content,
		})
	}
	return results
}
