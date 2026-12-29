// Package sourcesearch makes the one ordered list of results that every page of a search shows. It
// asks the sources of the search at the same time, merges what they give, and lets the ordering
// decide what comes first. A source that already reported without a failure is not asked again.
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
	Shortcut     searchqueries.Shortcut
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
	earlierReports map[string]searchresults.SourceReport,
) searchresults.ResultList {
	sources := s.sourcesOf(search)
	reports := reportsFrom(ctx, sources, search, earlierReports)
	orderedResults, ordered := s.ordering.OrderedResultsFor(
		ctx, search, searchresults.MergedResultsFrom(sourceResultsIn(sources, reports)),
	)
	return searchresults.ResultList{
		Results:         orderedResults,
		OrderingFailure: !ordered,
		SourceReports:   reportsByShortcut(sources, reports),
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
	earlierReports map[string]searchresults.SourceReport,
) []searchresults.SourceReport {
	reports := make([]searchresults.SourceReport, len(sources))
	var asks sync.WaitGroup
	for index, source := range sources {
		earlierReport, reported := earlierReports[string(source.Shortcut)]
		if reported && earlierReport.State != searchresults.SourceFailed {
			reports[index] = earlierReport
			continue
		}
		asks.Go(func() { reports[index] = source.ResultSource.ReportFor(ctx, search) })
	}
	asks.Wait()
	return reports
}

func sourceResultsIn(
	sources []OfferedSource,
	reports []searchresults.SourceReport,
) []searchresults.SourceResults {
	resultsOfSources := make([]searchresults.SourceResults, 0, len(sources))
	for index, source := range sources {
		resultsOfSources = append(resultsOfSources, searchresults.SourceResults{
			Source: string(source.Shortcut), Results: reports[index].Results,
		})
	}
	return resultsOfSources
}

func reportsByShortcut(
	sources []OfferedSource,
	reports []searchresults.SourceReport,
) map[string]searchresults.SourceReport {
	reportsByShortcut := make(map[string]searchresults.SourceReport, len(sources))
	for index, source := range sources {
		reportsByShortcut[string(source.Shortcut)] = reports[index]
	}
	return reportsByShortcut
}
