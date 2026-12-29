package searchresults_test

import (
	"reflect"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

func TestMergedResultsAlternateTheSourcesByPosition(t *testing.T) {
	mergedResults := searchresults.MergedResultsFrom([]searchresults.SourceReport{
		{Shortcut: "ct", Results: resultsAt("http://a.example/1")},
		{Shortcut: "ya", Results: resultsAt("http://b.example/1", "http://b.example/2")},
		{Shortcut: "br"},
	})

	want := []string{"http://a.example/1", "http://b.example/1", "http://b.example/2"}
	if got := mergedURLsOf(mergedResults); !reflect.DeepEqual(got, want) {
		t.Errorf("urls = %v, want %v", got, want)
	}
}

func TestMergedResultsHoldAURLOnceWithItsPlaceInEachSource(t *testing.T) {
	first := searchresults.Result{Title: "Page", URL: "HTTP://Shared.example:80"}
	second := searchresults.Result{
		Title:   "Other",
		URL:     "http://shared.example/",
		Snippet: "text",
	}

	mergedResults := searchresults.MergedResultsFrom([]searchresults.SourceReport{
		{
			Shortcut: "ct",
			Results:  []searchresults.Result{first, {URL: "http://a.example/"}, second},
		},
		{Shortcut: "ya", Results: []searchresults.Result{{URL: "http://b.example/"}, second}},
	})

	want := searchresults.MergedResult{
		Title: "Page", URL: "HTTP://Shared.example:80", Snippet: "text",
		Placements: []searchresults.Placement{
			{Source: "ct", Position: 1, Result: first},
			{Source: "ya", Position: 2, Result: second},
		},
	}
	if len(mergedResults) != 3 || !reflect.DeepEqual(mergedResults[0], want) {
		t.Errorf("merged results = %+v, want first %+v", mergedResults, want)
	}
}

func TestMergedResultsTakeAMissingTitleFromTheNextSource(t *testing.T) {
	mergedResults := searchresults.MergedResultsFrom([]searchresults.SourceReport{
		{Shortcut: "ct", Results: []searchresults.Result{{URL: "not a web URL"}}},
		{Shortcut: "ya", Results: []searchresults.Result{{Title: "T", URL: "not a web URL"}}},
	})

	if len(mergedResults) != 1 || mergedResults[0].Title != "T" {
		t.Errorf(
			"merged results = %+v, want one with the title of the second source",
			mergedResults,
		)
	}
}

func mergedURLsOf(mergedResults []searchresults.MergedResult) []string {
	urls := make([]string, 0, len(mergedResults))
	for _, result := range mergedResults {
		urls = append(urls, result.URL)
	}
	return urls
}

func resultsAt(urls ...string) []searchresults.Result {
	results := make([]searchresults.Result, 0, len(urls))
	for _, resultURL := range urls {
		results = append(results, searchresults.Result{URL: resultURL})
	}
	return results
}
