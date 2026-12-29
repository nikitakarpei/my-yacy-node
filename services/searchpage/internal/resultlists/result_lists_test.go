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

func sourceGiving(source searchqueries.Source, addresses ...string) resultlists.SearchedSource {
	var report searchresults.SourceReport
	for _, address := range addresses {
		report.Results = append(report.Results, searchresults.Result{Address: address})
	}
	return resultlists.SearchedSource{Source: source, ResultSource: fakeSource{report: report}}
}

func addressesOf(list searchresults.ResultList) []string {
	addresses := make([]string, 0, len(list.Results))
	for _, result := range list.Results {
		addresses = append(addresses, result.Address)
	}
	return addresses
}

func TestListForOrdersTheResultsOfTheChosenSources(t *testing.T) {
	failedSource := fakeSource{
		report: searchresults.SourceReport{State: searchresults.SourceFailure},
	}
	lists := resultlists.New([]resultlists.SearchedSource{
		sourceGiving("ct", "http://ct/1"),
		sourceGiving("ya", "http://ya/1"),
		{Source: "br", ResultSource: failedSource},
		sourceGiving("mw", "http://mw/1"),
	}, reversedOrdering{})

	list := lists.ListFor(
		t.Context(), searchqueries.Search{Sources: []searchqueries.Source{"ct", "ya", "br"}},
		nil,
	)

	if want := []string{"http://ya/1", "http://ct/1"}; !slices.Equal(addressesOf(list), want) {
		t.Errorf("addresses = %v, want %v", addressesOf(list), want)
	}
	if len(list.SourceReports) != 3 || list.OrderingFailure ||
		list.SourceReports["br"].State != searchresults.SourceFailure {
		t.Errorf("list = %+v, want a report of each chosen source", list)
	}
}

func TestListForKeepsTheMergedResultsWhenTheOrderingFails(t *testing.T) {
	lists := resultlists.New(
		[]resultlists.SearchedSource{sourceGiving("ct", "http://ct/1", "http://ct/2")},
		reversedOrdering{fails: true},
	)

	list := lists.ListFor(
		t.Context(), searchqueries.Search{Sources: []searchqueries.Source{"ct"}},
		nil,
	)

	if want := []string{"http://ct/1", "http://ct/2"}; !list.OrderingFailure ||
		!slices.Equal(addressesOf(list), want) {
		t.Errorf("list = %+v, want %v and the failure", list, want)
	}
}

func TestListForAsksOnlyTheSourcesThatFailedEarlier(t *testing.T) {
	lists := resultlists.New([]resultlists.SearchedSource{
		sourceGiving("ct", "http://ct/new"), sourceGiving("ya", "http://ya/new"),
	}, reversedOrdering{})

	list := lists.ListFor(
		t.Context(),
		searchqueries.Search{Sources: []searchqueries.Source{"ct", "ya"}},
		map[string]searchresults.SourceReport{
			"ct": {Results: []searchresults.Result{{Address: "http://ct/held"}}},
			"ya": {State: searchresults.SourceFailure},
		},
	)

	if want := []string{"http://ya/new", "http://ct/held"}; !slices.Equal(addressesOf(list), want) {
		t.Errorf("addresses = %v, want %v", addressesOf(list), want)
	}
}
