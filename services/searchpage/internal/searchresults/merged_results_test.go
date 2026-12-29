package searchresults_test

import (
	"reflect"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

func TestMergedResultsAlternateTheSourcesByPosition(t *testing.T) {
	mergedResults := searchresults.MergedResultsFrom([]searchresults.SourceResults{
		{Source: "ct", Results: resultsAt("http://a.example/1")},
		{Source: "ya", Results: resultsAt("http://b.example/1", "http://b.example/2")},
		{Source: "br"},
	})

	want := []string{"http://a.example/1", "http://b.example/1", "http://b.example/2"}
	if got := mergedAddressesOf(mergedResults); !reflect.DeepEqual(got, want) {
		t.Errorf("addresses = %v, want %v", got, want)
	}
}

func TestMergedResultsHoldAnAddressOnceWithItsPlaceInEachSource(t *testing.T) {
	first := searchresults.Result{Title: "Page", Address: "HTTP://Shared.example:80"}
	second := searchresults.Result{
		Title:   "Other",
		Address: "http://shared.example/",
		Snippet: "text",
	}

	mergedResults := searchresults.MergedResultsFrom([]searchresults.SourceResults{
		{
			Source:  "ct",
			Results: []searchresults.Result{first, {Address: "http://a.example/"}, second},
		},
		{Source: "ya", Results: []searchresults.Result{{Address: "http://b.example/"}, second}},
	})

	want := searchresults.MergedResult{
		Title: "Page", Address: "HTTP://Shared.example:80", Snippet: "text",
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
	mergedResults := searchresults.MergedResultsFrom([]searchresults.SourceResults{
		{Source: "ct", Results: []searchresults.Result{{Address: "not a web address"}}},
		{Source: "ya", Results: []searchresults.Result{{Title: "T", Address: "not a web address"}}},
	})

	if len(mergedResults) != 1 || mergedResults[0].Title != "T" {
		t.Errorf(
			"merged results = %+v, want one with the title of the second source",
			mergedResults,
		)
	}
}

func mergedAddressesOf(mergedResults []searchresults.MergedResult) []string {
	addresses := make([]string, 0, len(mergedResults))
	for _, result := range mergedResults {
		addresses = append(addresses, result.Address)
	}
	return addresses
}

func resultsAt(addresses ...string) []searchresults.Result {
	results := make([]searchresults.Result, 0, len(addresses))
	for _, address := range addresses {
		results = append(results, searchresults.Result{Address: address})
	}
	return results
}
