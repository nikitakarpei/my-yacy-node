// Package brave is the source plugin that searches the web through the Brave Search API. Each
// request costs money, so it asks for a further page only when the pages before it hold too few
// results and Brave has more.
package brave

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"net/textproto"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
)

const (
	searchPath           = "/res/v1/web/search"
	keyHeader            = "X-Subscription-Token"
	limitResetHeader     = "X-Ratelimit-Reset"
	quotaLimitedCode     = "QUOTA_LIMITED"
	largestPageSize      = 20
	largestAmountOfPages = 10
	statusLimited        = 429
	pageAgeLayout        = "2006-01-02T15:04:05"
	limitResetSplitter   = ","
	siteOperator         = "site:"
)

type BraveSearch struct{}

type searchSettings struct {
	Country    string `json:"country"`
	SafeSearch string `json:"safe_search"`
}

type resultPageWireForm struct {
	Query struct {
		MoreResultsAvailable bool `json:"more_results_available"`
	} `json:"query"`
	Web struct {
		Results []struct {
			Title       string `json:"title"`
			URL         string `json:"url"`
			Description string `json:"description"`
			PageAge     string `json:"page_age"`
		} `json:"results"`
	} `json:"web"`
}

type failureWireForm struct {
	Error struct {
		Code string `json:"code"`
	} `json:"error"`
}

func (BraveSearch) ConfigurationFailureOf(configuration sourcecontract.Configuration) string {
	settings, err := settingsFrom(configuration.Settings)
	switch {
	case err != nil:
		return err.Error()
	case !slices.Contains([]string{"", "off", "moderate", "strict"}, settings.SafeSearch):
		return "safe_search must be off, moderate or strict"
	case !slices.ContainsFunc(configuration.CredentialNames.Headers, isKeyHeader):
		return "the credentials need the header " + keyHeader
	default:
		return ""
	}
}

func settingsFrom(document json.RawMessage) (searchSettings, error) {
	var settings searchSettings
	if len(document) == 0 {
		return settings, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&settings); err != nil {
		return searchSettings{}, fmt.Errorf("read the settings: %w", err)
	}
	return settings, nil
}

func isKeyHeader(header string) bool {
	return textproto.CanonicalMIMEHeaderKey(header) == keyHeader
}

func (BraveSearch) NextRequestsFor(
	progress sourcecontract.SearchProgress,
) []sourcecontract.Request {
	amountOfPages := len(progress.Answers)
	if amountOfPages*largestPageSize >= progress.ResultLimit ||
		amountOfPages == largestAmountOfPages {
		return nil
	}
	if amountOfPages > 0 {
		lastPage, failure := resultPageFrom(progress.Answers[amountOfPages-1][0])
		if failure != "" || !lastPage.Query.MoreResultsAvailable {
			return nil
		}
	}
	return []sourcecontract.Request{{
		Method:  sourcecontract.GetMethod,
		Path:    searchPath,
		Query:   searchFormOf(progress),
		Headers: map[string][]string{"Accept": {"application/json"}},
	}}
}

func searchFormOf(progress sourcecontract.SearchProgress) map[string][]string {
	form := map[string][]string{
		"q":                {queryFrom(progress.Search)},
		"count":            {strconv.Itoa(min(progress.ResultLimit, largestPageSize))},
		"offset":           {strconv.Itoa(len(progress.Answers))},
		"result_filter":    {"web"},
		"text_decorations": {"false"},
	}
	settings, _ := settingsFrom(progress.Settings)
	if settings.Country != "" {
		form["country"] = []string{settings.Country}
	}
	if settings.SafeSearch != "" {
		form["safesearch"] = []string{settings.SafeSearch}
	}
	if progress.Search.Language != "" {
		form["search_lang"] = []string{braveLanguageOf(progress.Search.Language)}
	}
	return form
}

func queryFrom(search sourcecontract.Search) string {
	if search.Site == "" {
		return search.Text()
	}
	return search.Text() + " " + siteOperator + search.Site
}

func braveLanguageOf(language string) string {
	switch language {
	case "ja":
		return "jp"
	case "pt":
		return "pt-pt"
	case "zh":
		return "zh-hans"
	default:
		return language
	}
}

func (BraveSearch) FindingsFrom(progress sourcecontract.SearchProgress) sourcecontract.Findings {
	var findings sourcecontract.Findings
	for _, answers := range progress.Answers {
		resultPage, failure := resultPageFrom(answers[0])
		if failure != "" {
			findings.Failure = failure
			findings.PauseSeconds = pauseSecondsFrom(answers[0])
			break
		}
		findings.Results = append(findings.Results, resultsOf(resultPage)...)
	}
	return findings
}

func resultPageFrom(answer sourcecontract.Answer) (resultPageWireForm, string) {
	var resultPage resultPageWireForm
	if failure := answer.Failure(); failure != "" {
		return resultPage, strings.TrimSpace(failure + " " + failureCodeOf(answer))
	}
	if err := json.Unmarshal(answer.Body, &resultPage); err != nil {
		return resultPage, err.Error()
	}
	return resultPage, ""
}

func failureCodeOf(answer sourcecontract.Answer) string {
	var failure failureWireForm
	_ = json.Unmarshal(answer.Body, &failure)
	return failure.Error.Code
}

func pauseSecondsFrom(answer sourcecontract.Answer) int {
	resets := strings.Split(strings.Join(answer.Headers[limitResetHeader], limitResetSplitter),
		limitResetSplitter)
	if answer.Status != statusLimited {
		return 0
	}
	reset := resets[0]
	if failureCodeOf(answer) == quotaLimitedCode {
		reset = resets[len(resets)-1]
	}
	seconds, err := strconv.Atoi(strings.TrimSpace(reset))
	if err != nil {
		return 0
	}
	return seconds
}

func resultsOf(resultPage resultPageWireForm) []sourcecontract.Result {
	results := make([]sourcecontract.Result, 0, len(resultPage.Web.Results))
	for _, result := range resultPage.Web.Results {
		results = append(results, sourcecontract.Result{
			Title:           html.UnescapeString(result.Title),
			URL:             result.URL,
			Snippet:         html.UnescapeString(result.Description),
			PublicationDate: publicationDateFrom(result.PageAge),
		})
	}
	return results
}

func publicationDateFrom(pageAge string) string {
	publicationTime, err := time.Parse(pageAgeLayout, pageAge)
	if err != nil {
		return ""
	}
	return publicationTime.Format(time.RFC3339)
}
