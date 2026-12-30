// Package sitelimited keeps only the results of the site that a search names. The state of the
// source stays as it was, so a source without a page of the site still counts as answered.
package sitelimited

import (
	"context"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pagesite"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

type AskedSource interface {
	ReportFor(ctx context.Context, search searchqueries.Search) searchresults.SourceReport
}

type ResultSource struct {
	askedSource AskedSource
}

func New(askedSource AskedSource) *ResultSource {
	return &ResultSource{askedSource: askedSource}
}

func (s *ResultSource) ReportFor(
	ctx context.Context,
	search searchqueries.Search,
) searchresults.SourceReport {
	report := s.askedSource.ReportFor(ctx, search)
	report.Results = resultsOfSiteIn(search.Site, report.Results)
	return report
}

func resultsOfSiteIn(site pagesite.Site, results []searchresults.Result) []searchresults.Result {
	resultsOfSite := make([]searchresults.Result, 0, len(results))
	for _, result := range results {
		if site.Holds(result.URL) {
			resultsOfSite = append(resultsOfSite, result)
		}
	}
	return resultsOfSite
}
