// Package yacysearch is the source plugin that searches the YaCy network through the public
// yacysearch.json contract of a YaCy search server.
package yacysearch

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
)

const (
	searchPath          = "/yacysearch.json"
	fieldQuery          = "query"
	fieldMaximumRecords = "maximumRecords"
	fieldLanguage       = "lr"
	languagePrefix      = "lang_"
	siteOperator        = "site:"
)

type YaCySearch struct{}

type resultPageWireForm struct {
	Channels []struct {
		Items []struct {
			Title       string `json:"title"`
			Link        string `json:"link"`
			Description string `json:"description"`
			PubDate     string `json:"pubDate"`
		} `json:"items"`
	} `json:"channels"`
}

func (YaCySearch) ConfigurationFailureOf(configuration sourcecontract.Configuration) string {
	if len(configuration.Settings) > 0 {
		return "yacysearch has no settings"
	}
	return ""
}

func (YaCySearch) NextRequestsFor(progress sourcecontract.SearchProgress) []sourcecontract.Request {
	if len(progress.Answers) > 0 {
		return nil
	}
	return []sourcecontract.Request{{
		Method: sourcecontract.GetMethod,
		Path:   searchPath,
		Query:  searchFormOf(progress),
	}}
}

func (YaCySearch) FindingsFrom(progress sourcecontract.SearchProgress) sourcecontract.Findings {
	answer := progress.Answers[0][0]
	if failure := answer.Failure(); failure != "" {
		return sourcecontract.Findings{Failure: failure}
	}
	var resultPage resultPageWireForm
	if err := json.Unmarshal(answer.Body, &resultPage); err != nil {
		return sourcecontract.Findings{Failure: err.Error()}
	}
	return sourcecontract.Findings{Results: resultsOf(resultPage)}
}

func searchFormOf(progress sourcecontract.SearchProgress) map[string][]string {
	form := map[string][]string{
		fieldQuery:          {queryFrom(progress.Search)},
		fieldMaximumRecords: {strconv.Itoa(progress.ResultLimit)},
	}
	if progress.Search.Language != "" {
		form[fieldLanguage] = []string{languagePrefix + progress.Search.Language}
	}
	return form
}

func queryFrom(search sourcecontract.Search) string {
	if search.Site == "" {
		return search.Text()
	}
	return search.Text() + " " + siteOperator + search.Site
}

func resultsOf(resultPage resultPageWireForm) []sourcecontract.Result {
	var results []sourcecontract.Result
	for _, channel := range resultPage.Channels {
		for _, item := range channel.Items {
			results = append(results, sourcecontract.Result{
				Title:           item.Title,
				URL:             item.Link,
				Snippet:         item.Description,
				PublicationDate: publicationDateFrom(item.PubDate),
			})
		}
	}
	return results
}

func publicationDateFrom(pubDate string) string {
	publicationTime, err := time.Parse(time.RFC1123Z, pubDate)
	if err != nil {
		return ""
	}
	return publicationTime.Format(time.RFC3339)
}
