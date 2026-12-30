package brave_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpageplugins/brave"
)

var plugin = brave.BraveSearch{}

func pageOf(moreResults string, results string) sourcecontract.Answer {
	return sourcecontract.Answer{Status: 200, Body: []byte(
		`{"query":{"more_results_available":` + moreResults + `},"web":{"results":[` + results + `]}}`,
	)}
}

func limitAnswerWith(code string) sourcecontract.Answer {
	return sourcecontract.Answer{
		Status:  429,
		Headers: map[string][]string{"X-Ratelimit-Reset": {"1, 1419704"}},
		Body:    []byte(`{"error":{"code":"` + code + `"}}`),
	}
}

func progressWith(resultLimit int, answers ...sourcecontract.Answer) sourcecontract.SearchProgress {
	progress := sourcecontract.SearchProgress{
		Search:      sourcecontract.Search{Words: []string{"free", "software"}, Language: "ja"},
		Settings:    []byte(`{"country":"DE","safe_search":"off"}`),
		ResultLimit: resultLimit,
	}
	for _, answer := range answers {
		progress.Answers = append(progress.Answers, []sourcecontract.Answer{answer})
	}
	return progress
}

func TestNextRequestsForAsksForTheFirstPage(t *testing.T) {
	requests := plugin.NextRequestsFor(progressWith(15))

	want := []sourcecontract.Request{{
		Method:  "GET",
		Path:    "/res/v1/web/search",
		Headers: map[string][]string{"Accept": {"application/json"}},
		Query: map[string][]string{
			"q": {"free software"}, "count": {"15"}, "offset": {"0"}, "country": {"DE"},
			"safesearch": {"off"}, "search_lang": {"jp"}, "result_filter": {"web"},
			"text_decorations": {"false"},
		},
	}}
	if !reflect.DeepEqual(requests, want) {
		t.Errorf("requests = %+v, want %+v", requests, want)
	}
}

func TestNextRequestsForAsksForAFurtherPageOnlyWhenItNeedsOne(t *testing.T) {
	more := pageOf("true", "")
	tenPages := make([]sourcecontract.Answer, 10)
	for index := range tenPages {
		tenPages[index] = more
	}
	for name, step := range map[string]struct {
		progress sourcecontract.SearchProgress
		offset   string
	}{
		"limit not reached": {progressWith(50, more, more), "2"},
		"limit reached":     {progressWith(40, more, more), ""},
		"no more results":   {progressWith(50, pageOf("false", "")), ""},
		"failed page":       {progressWith(50, limitAnswerWith("RATE_LIMITED")), ""},
		"last page":         {progressWith(1000, tenPages...), ""},
	} {
		t.Run(name, func(t *testing.T) {
			var offset string
			if requests := plugin.NextRequestsFor(step.progress); len(requests) == 1 {
				offset = requests[0].Query["offset"][0]
			}
			if offset != step.offset {
				t.Errorf("offset = %q, want %q", offset, step.offset)
			}
		})
	}
}

func TestNextRequestsForASearchOfOneSiteNameTheSite(t *testing.T) {
	progress := progressWith(15)
	progress.Search.Site = "example.com"

	query := plugin.NextRequestsFor(progress)[0].Query

	if want := []string{"free software site:example.com"}; !reflect.DeepEqual(query["q"], want) {
		t.Errorf("q = %q, want %q", query["q"], want)
	}
}

func TestFindingsFromJoinsThePagesAsPlainText(t *testing.T) {
	findings := plugin.FindingsFrom(progressWith(50,
		pageOf("true", `{"title":"Q&amp;A","url":"https://a.example/","description":"it&#x27;s",`+
			`"page_age":"2026-05-05T10:00:00"}`),
		pageOf("false", `{"title":"B","url":"https://b.example/","description":"second"}`),
	))

	want := sourcecontract.Findings{Results: []sourcecontract.Result{
		{
			Title: "Q&A", URL: "https://a.example/", Snippet: "it's",
			PublicationDate: "2026-05-05T10:00:00Z",
		},
		{Title: "B", URL: "https://b.example/", Snippet: "second"},
	}}
	if !reflect.DeepEqual(findings, want) {
		t.Errorf("findings = %+v, want %+v", findings, want)
	}
}

func TestFindingsFromSaysWhatFailedAndWhenToTryAgain(t *testing.T) {
	for name, failure := range map[string]struct {
		answer       sourcecontract.Answer
		text         string
		pauseSeconds int
	}{
		"rate limit": {limitAnswerWith("RATE_LIMITED"), "status 429 RATE_LIMITED", 1},
		"quota":      {limitAnswerWith("QUOTA_LIMITED"), "status 429 QUOTA_LIMITED", 1419704},
		"no reset":   {sourcecontract.Answer{Status: 429}, "status 429", 0},
		"bad key":    {sourcecontract.Answer{Status: 422}, "status 422", 0},
		"timeout":    {sourcecontract.Answer{NoAnswerReason: "timeout"}, "timeout", 0},
		"no JSON":    {sourcecontract.Answer{Status: 200, Body: []byte("<")}, "invalid", 0},
	} {
		t.Run(name, func(t *testing.T) {
			findings := plugin.FindingsFrom(progressWith(50,
				pageOf("true", `{"url":"https://a.example/"}`), failure.answer))
			if !strings.HasPrefix(findings.Failure, failure.text) ||
				findings.PauseSeconds != failure.pauseSeconds || len(findings.Results) != 1 {
				t.Errorf("findings = %+v, want the first page and %q", findings, failure.text)
			}
		})
	}
}

func TestConfigurationFailureOfNeedsAKeyAndKnownSettings(t *testing.T) {
	key := sourcecontract.CredentialNames{Headers: []string{"x-subscription-token"}}
	for text, configuration := range map[string]sourcecontract.Configuration{
		"":                     {CredentialNames: key, Settings: []byte(`{"safe_search":"strict"}`)},
		"X-Subscription-Token": {},
		"safe_search":          {CredentialNames: key, Settings: []byte(`{"safe_search":"no"}`)},
		"color":                {CredentialNames: key, Settings: []byte(`{"color":"red"}`)},
	} {
		failure := plugin.ConfigurationFailureOf(configuration)
		if (text == "") != (failure == "") || !strings.Contains(failure, text) {
			t.Errorf("failure = %q, want %q", failure, text)
		}
	}
}
