package corpustext_test

import (
	"reflect"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpageplugins/corpustext"
)

var plugin = corpustext.CorpusText{}

func searchProgress(answers ...sourcecontract.Answer) sourcecontract.SearchProgress {
	progress := sourcecontract.SearchProgress{
		Search:      sourcecontract.Search{Words: []string{"free", "software"}, Language: "de"},
		ResultLimit: 50,
	}
	if len(answers) > 0 {
		progress.Answers = [][]sourcecontract.Answer{answers}
	}
	return progress
}

func TestNextRequestsForAsksOnceForAllResults(t *testing.T) {
	requests := plugin.NextRequestsFor(searchProgress())

	want := []sourcecontract.Request{{
		Method: "GET",
		Path:   "/search",
		Query: map[string][]string{
			"query": {"free software"}, "language": {"de"}, "limit": {"50"},
		},
	}}
	if !reflect.DeepEqual(requests, want) {
		t.Errorf("requests = %+v, want %+v", requests, want)
	}
	if later := plugin.NextRequestsFor(
		searchProgress(sourcecontract.Answer{Status: 200}),
	); len(later) != 0 {
		t.Errorf("requests after the answer = %+v, want none", later)
	}
}

func TestNextRequestsForASearchOfOneSiteNameTheSite(t *testing.T) {
	progress := searchProgress()
	progress.Search.Site = "example.com"

	query := plugin.NextRequestsFor(progress)[0].Query

	if want := []string{"example.com"}; !reflect.DeepEqual(query["site"], want) {
		t.Errorf("site = %q, want %q", query["site"], want)
	}
}

func TestFindingsFromGivesTheMatchesInTheirOrder(t *testing.T) {
	findings := plugin.FindingsFrom(searchProgress(sourcecontract.Answer{
		Status: 200,
		Body: []byte(`{"matches":[{"url":"https://a.example/","title":"A","snippet":"first"},` +
			`{"url":"https://b.example/","title":"B","snippet":"second"}]}`),
	}))

	want := sourcecontract.Findings{Results: []sourcecontract.Result{
		{Title: "A", URL: "https://a.example/", Snippet: "first"},
		{Title: "B", URL: "https://b.example/", Snippet: "second"},
	}}
	if !reflect.DeepEqual(findings, want) {
		t.Errorf("findings = %+v, want %+v", findings, want)
	}
}

func TestFindingsFromSaysWhyThereAreNoResults(t *testing.T) {
	for name, answer := range map[string]sourcecontract.Answer{
		"timeout":    {NoAnswerReason: sourcecontract.TimeoutReason},
		"status 502": {Status: 502},
		"no JSON":    {Status: 200, Body: []byte("<html>")},
	} {
		t.Run(name, func(t *testing.T) {
			findings := plugin.FindingsFrom(searchProgress(answer))
			if findings.Failure == "" || len(findings.Results) != 0 {
				t.Errorf("findings = %+v, want only a failure", findings)
			}
		})
	}
}

func TestConfigurationFailureOfRefusesSettings(t *testing.T) {
	if failure := plugin.ConfigurationFailureOf(sourcecontract.Configuration{}); failure != "" {
		t.Errorf("failure = %q, want none", failure)
	}
	if failure := plugin.ConfigurationFailureOf(
		sourcecontract.Configuration{Settings: []byte(`{"color":"red"}`)},
	); failure == "" {
		t.Error("settings that corpustext does not have were accepted")
	}
}
