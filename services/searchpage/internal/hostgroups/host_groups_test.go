package hostgroups_test

import (
	"reflect"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/hostgroups"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

func resultsAt(urls ...string) []searchresults.MergedResult {
	results := make([]searchresults.MergedResult, 0, len(urls))
	for _, resultURL := range urls {
		results = append(results, searchresults.MergedResult{URL: resultURL})
	}
	return results
}

func TestAGroupPerHostTakesThePlaceOfTheBestResultOfTheHost(t *testing.T) {
	groups := hostgroups.GroupsPerHostFrom(resultsAt(
		"https://a.example/1", "https://b.example/", "http://www.a.example/2",
		"https://docs.a.example/",
	))

	want := []hostgroups.HostGroup{
		{Host: "a.example", Results: resultsAt("https://a.example/1", "http://www.a.example/2")},
		{Host: "b.example", Results: resultsAt("https://b.example/")},
		{Host: "docs.a.example", Results: resultsAt("https://docs.a.example/")},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Errorf("groups = %+v, want %+v", groups, want)
	}
}

func TestAGroupPerHostShowsFourResultsAndTellsOfMore(t *testing.T) {
	results := resultsAt(
		"https://a.example/1", "https://a.example/2", "https://a.example/3",
		"https://a.example/4", "https://a.example/5", "https://a.example/6",
	)

	for amountOfResults, hasMoreResults := range map[int]bool{4: false, 5: true, 6: true} {
		groups := hostgroups.GroupsPerHostFrom(results[:amountOfResults])

		want := []hostgroups.HostGroup{
			{Host: "a.example", Results: results[:4], HasMoreResults: hasMoreResults},
		}
		if !reflect.DeepEqual(groups, want) {
			t.Errorf("groups of %d results = %+v, want %+v", amountOfResults, groups, want)
		}
	}
}

func TestAGroupPerResultKeepsEachResultInItsPlace(t *testing.T) {
	groups := hostgroups.GroupsPerResultFrom(
		resultsAt("https://a.example/1", "https://a.example/2"),
	)

	want := []hostgroups.HostGroup{
		{Host: "a.example", Results: resultsAt("https://a.example/1")},
		{Host: "a.example", Results: resultsAt("https://a.example/2")},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Errorf("groups = %+v, want %+v", groups, want)
	}
}
