package sitelimited_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultsources/sitelimited"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

type fakeSource struct{ results []searchresults.Result }

func (s fakeSource) ReportFor(context.Context, searchqueries.Search) searchresults.SourceReport {
	return searchresults.SourceReport{State: searchresults.SourceIncomplete, Results: s.results}
}

func TestReportForKeepsTheResultsOfTheSiteAndTheStateOfTheSource(t *testing.T) {
	ofSite := searchresults.Result{URL: "https://docs.example.com/"}
	ofOtherSite := searchresults.Result{URL: "https://other.org/"}
	source := sitelimited.New(
		fakeSource{results: []searchresults.Result{ofOtherSite, ofSite}},
	)

	for query, want := range map[string][]searchresults.Result{
		"page site:example.com": {ofSite},
		"page site:absent.org":  {},
		"page":                  {ofOtherSite, ofSite},
	} {
		report := source.ReportFor(t.Context(), searchqueries.SearchFrom(query, "", nil))

		if !reflect.DeepEqual(report.Results, want) ||
			report.State != searchresults.SourceIncomplete {
			t.Errorf("%q gave %+v, want %v from an incomplete source", query, report, want)
		}
	}
}
