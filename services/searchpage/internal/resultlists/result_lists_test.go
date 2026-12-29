package resultlists_test

import (
	"context"
	"slices"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultlists"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

type fakeSource struct {
	report searchresults.SourceReport
}

func (s fakeSource) ReportFor(
	context.Context, searchqueries.Search,
) searchresults.SourceReport {
	return s.report
}

type reversedOrdering struct{ fails bool }

func (o reversedOrdering) OrderedResultsFor(
	_ context.Context,
	_ searchqueries.Search,
	mergedResults []searchresults.MergedResult,
) ([]searchresults.MergedResult, bool) {
	if o.fails {
		return mergedResults, false
	}
	orderedResults := slices.Clone(mergedResults)
	slices.Reverse(orderedResults)
	return orderedResults, true
}

func sourceGiving(shortcut searchqueries.Shortcut, urls ...string) resultlists.OfferedSource {
	var report searchresults.SourceReport
	for _, resultURL := range urls {
		report.Results = append(report.Results, searchresults.Result{URL: resultURL})
	}
	return resultlists.OfferedSource{Shortcut: shortcut, ResultSource: fakeSource{report: report}}
}

func urlsOf(list searchresults.ResultList) []string {
	urls := make([]string, 0, len(list.Results))
	for _, result := range list.Results {
		urls = append(urls, result.URL)
	}
	return urls
}

func TestListForOrdersTheResultsOfTheChosenSources(t *testing.T) {
	failedSource := fakeSource{
		report: searchresults.SourceReport{State: searchresults.SourceFailed},
	}
	lists := resultlists.New([]resultlists.OfferedSource{
		sourceGiving("ct", "http://ct/1"),
		sourceGiving("ya", "http://ya/1"),
		{Shortcut: "br", ResultSource: failedSource},
		sourceGiving("mw", "http://mw/1"),
	}, reversedOrdering{})

	list := lists.ListFor(
		t.Context(), searchqueries.Search{Shortcuts: []searchqueries.Shortcut{"ct", "ya", "br"}},
		nil,
	)

	if want := []string{"http://ya/1", "http://ct/1"}; !slices.Equal(urlsOf(list), want) {
		t.Errorf("urls = %v, want %v", urlsOf(list), want)
	}
	if len(list.SourceReports) != 3 || list.OrderingFailure ||
		list.SourceReports["br"].State != searchresults.SourceFailed {
		t.Errorf("list = %+v, want a report of each chosen source", list)
	}
}

func TestListForKeepsTheMergedResultsWhenTheOrderingFails(t *testing.T) {
	lists := resultlists.New(
		[]resultlists.OfferedSource{sourceGiving("ct", "http://ct/1", "http://ct/2")},
		reversedOrdering{fails: true},
	)

	list := lists.ListFor(
		t.Context(), searchqueries.Search{Shortcuts: []searchqueries.Shortcut{"ct"}},
		nil,
	)

	if want := []string{"http://ct/1", "http://ct/2"}; !list.OrderingFailure ||
		!slices.Equal(urlsOf(list), want) {
		t.Errorf("list = %+v, want %v and the failure", list, want)
	}
}

func TestListForAsksOnlyTheSourcesThatFailedEarlier(t *testing.T) {
	lists := resultlists.New([]resultlists.OfferedSource{
		sourceGiving("ct", "http://ct/new"), sourceGiving("ya", "http://ya/new"),
	}, reversedOrdering{})

	list := lists.ListFor(
		t.Context(),
		searchqueries.Search{Shortcuts: []searchqueries.Shortcut{"ct", "ya"}},
		map[string]searchresults.SourceReport{
			"ct": {Results: []searchresults.Result{{URL: "http://ct/held"}}},
			"ya": {State: searchresults.SourceFailed},
		},
	)

	if want := []string{"http://ya/new", "http://ct/held"}; !slices.Equal(urlsOf(list), want) {
		t.Errorf("urls = %v, want %v", urlsOf(list), want)
	}
}
