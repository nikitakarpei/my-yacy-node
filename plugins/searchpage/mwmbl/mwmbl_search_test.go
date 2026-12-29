package mwmbl_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpageplugins/mwmbl"
)

var plugin = mwmbl.MwmblSearch{}

func progressWith(answers ...sourcecontract.Answer) sourcecontract.SearchProgress {
	progress := sourcecontract.SearchProgress{
		Search:      sourcecontract.Search{Words: []string{"free", "software"}},
		ResultLimit: 50,
	}
	if len(answers) > 0 {
		progress.Answers = [][]sourcecontract.Answer{answers}
	}
	return progress
}

func TestNextRequestsForAsksOnceForAllResults(t *testing.T) {
	want := []sourcecontract.Request{{
		Method: "GET",
		Path:   "/api/v2/search/",
		Query:  map[string][]string{"q": {"free software"}},
	}}
	if requests := plugin.NextRequestsFor(progressWith()); !reflect.DeepEqual(requests, want) {
		t.Errorf("requests = %+v, want %+v", requests, want)
	}
	if later := plugin.NextRequestsFor(
		progressWith(sourcecontract.Answer{Status: 200}),
	); len(later) != 0 {
		t.Errorf("requests after the answer = %+v, want none", later)
	}
}

func TestASearchInOneLanguageAsksNothingAndFindsNothing(t *testing.T) {
	progress := progressWith()
	progress.Search.Language = "de"

	if requests := plugin.NextRequestsFor(progress); len(requests) != 0 {
		t.Errorf("requests = %+v, want none", requests)
	}
	if findings := plugin.FindingsFrom(progress); !reflect.DeepEqual(
		findings, sourcecontract.Findings{},
	) {
		t.Errorf("findings = %+v, want none", findings)
	}
}

func TestFindingsFromGivesTheResultsInTheirOrder(t *testing.T) {
	findings := plugin.FindingsFrom(progressWith(sourcecontract.Answer{
		Status: 200,
		Body: []byte(`{"query":"free software","number_of_results":2,"results":[` +
			`{"url":"https://gnu.org","title":"The GNU Operating System",` +
			`"title_highlights":[],"content":"What is GNU?","engine":"user","score":1.0},` +
			`{"url":"https://fsf.org","title":"Front Page","content":"","engine":"mwmbl"}],` +
			`"images":[],"widgets":[],"monthly_usage":null}`),
	}))

	want := sourcecontract.Findings{Results: []sourcecontract.Result{
		{Title: "The GNU Operating System", URL: "https://gnu.org", Snippet: "What is GNU?"},
		{Title: "Front Page", URL: "https://fsf.org"},
	}}
	if !reflect.DeepEqual(findings, want) {
		t.Errorf("findings = %+v, want %+v", findings, want)
	}
}

func TestFindingsFromSaysWhyThereAreNoResults(t *testing.T) {
	for name, failure := range map[string]struct {
		text   string
		answer sourcecontract.Answer
	}{
		"timeout": {"timeout", sourcecontract.Answer{NoAnswerReason: "timeout"}},
		"bad key": {"status 401 Invalid API key.", sourcecontract.Answer{
			Status: 401, Body: []byte(`{"detail":"Invalid API key."}`),
		}},
		"proxy error": {"status 502", sourcecontract.Answer{Status: 502, Body: []byte("<html>")}},
		"no JSON":     {"invalid", sourcecontract.Answer{Status: 200, Body: []byte("<html>")}},
	} {
		t.Run(name, func(t *testing.T) {
			findings := plugin.FindingsFrom(progressWith(failure.answer))
			if !strings.HasPrefix(findings.Failure, failure.text) || len(findings.Results) != 0 {
				t.Errorf("findings = %+v, want only %q", findings, failure.text)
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
		t.Error("settings that mwmbl does not have were accepted")
	}
}
