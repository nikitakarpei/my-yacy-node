package amountlimited_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultsources/amountlimited"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

type fakeSource struct{ results []searchresults.Result }

func (s fakeSource) ReportFor(context.Context, searchqueries.Search) searchresults.SourceReport {
	return searchresults.SourceReport{Results: s.results}
}

func TestReportForKeepsTheFirstResultsUpToTheLimit(t *testing.T) {
	results := []searchresults.Result{{URL: "http://a/"}, {URL: "http://b/"}, {URL: "http://c/"}}

	for resultLimit, want := range map[int][]searchresults.Result{2: results[:2], 5: results} {
		report := amountlimited.New(fakeSource{results: results}, resultLimit).
			ReportFor(t.Context(), searchqueries.Search{})

		if !reflect.DeepEqual(report.Results, want) {
			t.Errorf("results up to %d = %v, want %v", resultLimit, report.Results, want)
		}
	}
}
