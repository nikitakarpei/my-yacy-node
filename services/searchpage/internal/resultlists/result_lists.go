// Package resultlists makes the one ordered list of results that every page of a search shows. It
// asks the sources of the search at the same time, merges what they give, and lets the ordering
// decide what comes first. A source that already reported without a failure is not asked again.
package resultlists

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

type SearchedSource struct {
	ResultSource ResultSource
	Source       searchqueries.Source
}

type ResultLists struct {
	ordering ResultOrdering
	sources  []SearchedSource
}

func New(sources []SearchedSource, ordering ResultOrdering) *ResultLists {
	return &ResultLists{sources: sources, ordering: ordering}
}

func (l *ResultLists) ListFor(
	ctx context.Context,
	search searchqueries.Search,
	earlierReports map[string]searchresults.SourceReport,
) searchresults.ResultList {
	sources := l.sourcesOf(search)
	reports := reportsFrom(ctx, sources, search, earlierReports)
	orderedResults, ordered := l.ordering.OrderedResultsFor(
		ctx, search, searchresults.MergedResultsFrom(sourceResultsIn(sources, reports)),
	)
	return searchresults.ResultList{
		Results:         orderedResults,
		OrderingFailure: !ordered,
		SourceReports:   reportsBySource(sources, reports),
	}
}

func (l *ResultLists) sourcesOf(search searchqueries.Search) []SearchedSource {
	sources := make([]SearchedSource, 0, len(search.Sources))
	for _, source := range l.sources {
		if slices.Contains(search.Sources, source.Source) {
			sources = append(sources, source)
		}
	}
	return sources
}

func reportsFrom(
	ctx context.Context,
	sources []SearchedSource,
	search searchqueries.Search,
	earlierReports map[string]searchresults.SourceReport,
) []searchresults.SourceReport {
	reports := make([]searchresults.SourceReport, len(sources))
	var asks sync.WaitGroup
	for index, source := range sources {
		earlierReport, reported := earlierReports[string(source.Source)]
		if reported && earlierReport.State != searchresults.SourceFailure {
			reports[index] = earlierReport
			continue
		}
		asks.Go(func() { reports[index] = source.ResultSource.ReportFor(ctx, search) })
	}
	asks.Wait()
	return reports
}

func sourceResultsIn(
	sources []SearchedSource,
	reports []searchresults.SourceReport,
) []searchresults.SourceResults {
	resultsOfSources := make([]searchresults.SourceResults, 0, len(sources))
	for index, source := range sources {
		resultsOfSources = append(resultsOfSources, searchresults.SourceResults{
			Source: string(source.Source), Results: reports[index].Results,
		})
	}
	return resultsOfSources
}

func reportsBySource(
	sources []SearchedSource,
	reports []searchresults.SourceReport,
) map[string]searchresults.SourceReport {
	reportsBySource := make(map[string]searchresults.SourceReport, len(sources))
	for index, source := range sources {
		reportsBySource[string(source.Source)] = reports[index]
	}
	return reportsBySource
}
