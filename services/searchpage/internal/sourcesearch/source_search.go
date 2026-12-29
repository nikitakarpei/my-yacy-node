// Package sourcesearch makes the one ordered list of results that every page of a search shows. It
// asks the sources of the search at the same time, merges what they give, and lets the ordering
// decide what comes first. A source that already answered is not asked again.
package sourcesearch

import (
	"context"
	"slices"
	"sync"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

type ResultSource interface {
	ReportFor(ctx context.Context, search searchqueries.Search) searchresults.SourceReport
}

type ResultOrdering interface {
	OrderedResultsFor(
		ctx context.Context,
		search searchqueries.Search,
		mergedResults []searchresults.MergedResult,
	) ([]searchresults.MergedResult, bool)
}

type OfferedSource struct {
	ResultSource ResultSource
	Shortcut     string
}

type SourceSearch struct {
	ordering ResultOrdering
	sources  []OfferedSource
}

func New(sources []OfferedSource, ordering ResultOrdering) *SourceSearch {
	return &SourceSearch{sources: sources, ordering: ordering}
}

func (s *SourceSearch) ResultListFor(
	ctx context.Context,
	search searchqueries.Search,
	earlierReports []searchresults.SourceReport,
) searchresults.ResultList {
	sources := s.sourcesOf(search)
	reports := reportsFrom(ctx, sources, search, earlierReports)
	orderedResults, ordered := s.ordering.OrderedResultsFor(
		ctx, search, searchresults.MergedResultsFrom(reports),
	)
	return searchresults.ResultList{
		Results:         orderedResults,
		OrderingFailure: !ordered,
		SourceReports:   reports,
	}
}

func (s *SourceSearch) sourcesOf(search searchqueries.Search) []OfferedSource {
	sources := make([]OfferedSource, 0, len(search.Shortcuts))
	for _, source := range s.sources {
		if slices.Contains(search.Shortcuts, source.Shortcut) {
			sources = append(sources, source)
		}
	}
	return sources
}

func reportsFrom(
	ctx context.Context,
	sources []OfferedSource,
	search searchqueries.Search,
	earlierReports []searchresults.SourceReport,
) []searchresults.SourceReport {
	reports := make([]searchresults.SourceReport, len(sources))
	var asks sync.WaitGroup
	for index, source := range sources {
		if report, answered := source.answeredReportIn(earlierReports); answered {
			reports[index] = report
			continue
		}
		asks.Go(func() {
			reports[index] = source.ResultSource.ReportFor(ctx, search)
			reports[index].Shortcut = source.Shortcut
		})
	}
	asks.Wait()
	return reports
}

func (s OfferedSource) answeredReportIn(
	earlierReports []searchresults.SourceReport,
) (searchresults.SourceReport, bool) {
	for _, report := range earlierReports {
		if report.Shortcut == s.Shortcut {
			return report, !report.IsUnanswered()
		}
	}
	return searchresults.SourceReport{}, false
}
