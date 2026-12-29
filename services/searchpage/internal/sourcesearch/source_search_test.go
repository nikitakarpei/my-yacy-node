package sourcesearch_test

import (
	"context"
	"slices"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcesearch"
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

func sourceGiving(shortcut string, urls ...string) sourcesearch.OfferedSource {
	var report searchresults.SourceReport
	for _, resultURL := range urls {
		report.Results = append(report.Results, searchresults.Result{URL: resultURL})
	}
	return sourcesearch.OfferedSource{Shortcut: shortcut, ResultSource: fakeSource{report: report}}
}

func urlsOf(list searchresults.ResultList) []string {
	urls := make([]string, 0, len(list.Results))
	for _, result := range list.Results {
		urls = append(urls, result.URL)
	}
	return urls
}

func TestResultListForOrdersTheResultsOfTheChosenSources(t *testing.T) {
	failedSource := fakeSource{
		report: searchresults.SourceReport{State: searchresults.SourceFailed},
	}
	sourceSearch := sourcesearch.New([]sourcesearch.OfferedSource{
		sourceGiving("ct", "http://ct/1"),
		sourceGiving("ya", "http://ya/1"),
		{Shortcut: "br", ResultSource: failedSource},
		sourceGiving("mw", "http://mw/1"),
	}, reversedOrdering{})

	list := sourceSearch.ResultListFor(
		t.Context(), searchqueries.Search{Shortcuts: []string{"ct", "ya", "br"}},
		nil,
	)

	if want := []string{"http://ya/1", "http://ct/1"}; !slices.Equal(urlsOf(list), want) {
		t.Errorf("urls = %v, want %v", urlsOf(list), want)
	}
	if len(list.SourceReports) != 3 || list.OrderingFailure ||
		list.SourceReports[2].State != searchresults.SourceFailed {
		t.Errorf("list = %+v, want a report of each chosen source", list)
	}
}

func TestResultListForKeepsTheMergedResultsWhenTheOrderingFails(t *testing.T) {
	sourceSearch := sourcesearch.New(
		[]sourcesearch.OfferedSource{sourceGiving("ct", "http://ct/1", "http://ct/2")},
		reversedOrdering{fails: true},
	)

	list := sourceSearch.ResultListFor(
		t.Context(), searchqueries.Search{Shortcuts: []string{"ct"}},
		nil,
	)

	if want := []string{"http://ct/1", "http://ct/2"}; !list.OrderingFailure ||
		!slices.Equal(urlsOf(list), want) {
		t.Errorf("list = %+v, want %v and the failure", list, want)
	}
}

func TestResultListForAsksOnlyTheSourcesThatDidNotAnswerEarlier(t *testing.T) {
	sourceSearch := sourcesearch.New([]sourcesearch.OfferedSource{
		sourceGiving("ct", "http://ct/new"),
		sourceGiving("ya", "http://ya/new"),
		sourceGiving("br", "http://br/new"),
	}, reversedOrdering{})

	list := sourceSearch.ResultListFor(
		t.Context(),
		searchqueries.Search{Shortcuts: []string{"ct", "ya", "br"}},
		[]searchresults.SourceReport{
			{Shortcut: "ct", Results: []searchresults.Result{{URL: "http://ct/earlier"}}},
			{Shortcut: "ya", State: searchresults.SourceFailed},
			{Shortcut: "br", State: searchresults.SourcePaused},
		},
	)

	if want := []string{
		"http://br/new", "http://ya/new", "http://ct/earlier",
	}; !slices.Equal(urlsOf(list), want) {
		t.Errorf("urls = %v, want %v", urlsOf(list), want)
	}
}
