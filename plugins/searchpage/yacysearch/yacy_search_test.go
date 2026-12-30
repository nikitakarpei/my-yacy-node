package yacysearch_test

import (
	"reflect"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpageplugins/yacysearch"
)

var plugin = yacysearch.YaCySearch{}

func searchProgress(
	language string,
	answers ...sourcecontract.Answer,
) sourcecontract.SearchProgress {
	progress := sourcecontract.SearchProgress{
		Search:      sourcecontract.Search{Words: []string{"free", "software"}, Language: language},
		ResultLimit: 50,
	}
	if len(answers) > 0 {
		progress.Answers = [][]sourcecontract.Answer{answers}
	}
	return progress
}

func TestNextRequestsForAsksOnceForAllResults(t *testing.T) {
	requests := plugin.NextRequestsFor(searchProgress("de"))

	want := []sourcecontract.Request{{
		Method: "GET",
		Path:   "/yacysearch.json",
		Query: map[string][]string{
			"query": {"free software"}, "maximumRecords": {"50"}, "lr": {"lang_de"},
		},
	}}
	if !reflect.DeepEqual(requests, want) {
		t.Errorf("requests = %+v, want %+v", requests, want)
	}
	if later := plugin.NextRequestsFor(
		searchProgress("de", sourcecontract.Answer{Status: 200}),
	); len(later) != 0 {
		t.Errorf("requests after the answer = %+v, want none", later)
	}
}

func TestNextRequestsForASearchInAllLanguagesNameNoLanguage(t *testing.T) {
	if _, named := plugin.NextRequestsFor(searchProgress(""))[0].Query["lr"]; named {
		t.Error("a search in all languages names a language")
	}
}

func TestNextRequestsForASearchOfOneSiteNameTheSite(t *testing.T) {
	progress := searchProgress("de")
	progress.Search.Site = "example.com"

	query := plugin.NextRequestsFor(progress)[0].Query

	if want := []string{
		"free software site:example.com",
	}; !reflect.DeepEqual(
		query["query"],
		want,
	) {
		t.Errorf("query = %q, want %q", query["query"], want)
	}
}

func TestFindingsFromGivesTheItemsOfAllChannelsInTheirOrder(t *testing.T) {
	findings := plugin.FindingsFrom(searchProgress("", sourcecontract.Answer{
		Status: 200,
		Body: []byte(`{"channels":[{"items":[{"title":"A","link":"https://a.example/",` +
			`"description":"first","pubDate":"Tue, 05 May 2026 10:00:00 +0200"}]},` +
			`{"items":[{"title":"B","link":"https://b.example/","description":"second",` +
			`"pubDate":""}]}]}`),
	}))

	want := sourcecontract.Findings{Results: []sourcecontract.Result{
		{
			Title: "A", URL: "https://a.example/", Snippet: "first",
			PublicationDate: "2026-05-05T10:00:00+02:00",
		},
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
			findings := plugin.FindingsFrom(searchProgress("", answer))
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
		t.Error("settings that yacysearch does not have were accepted")
	}
}
