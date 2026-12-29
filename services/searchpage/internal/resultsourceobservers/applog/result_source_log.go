// Package applog reports to the service log what a source plugin says about a search that did not
// give all its results.
package applog

import (
	"context"
	"log/slog"
)

const (
	msgSourceFailed       = "source failed"
	msgSourceGaveOnlyPart = "source gave only a part of its results"
	msgResultsDropped     = "source gave results without a web URL"
)

type ResultSourceLog struct {
	source string
}

func For(source string) ResultSourceLog {
	return ResultSourceLog{source: source}
}

func (l ResultSourceLog) SourceFailed(ctx context.Context, failure string) {
	slog.WarnContext(ctx, msgSourceFailed,
		slog.String("source", l.source), slog.String("failure", failure))
}

func (l ResultSourceLog) SourceGaveOnlyPart(ctx context.Context, failure string) {
	slog.WarnContext(ctx, msgSourceGaveOnlyPart,
		slog.String("source", l.source), slog.String("failure", failure))
}

func (l ResultSourceLog) ResultsDropped(ctx context.Context, amount int) {
	slog.WarnContext(ctx, msgResultsDropped,
		slog.String("source", l.source), slog.Int("amount", amount))
}

const (
	msgCorpusTextSearchFailed = "corpustext search failed"
	msgYaCySearchFailed       = "YaCy network search failed"
)

type CorpusTextLog struct{}

func (CorpusTextLog) SearchFailed(ctx context.Context, err error) {
	slog.WarnContext(ctx, msgCorpusTextSearchFailed, slog.Any("error", err))
}

type YaCySearchLog struct{}

func (YaCySearchLog) SearchFailed(ctx context.Context, err error) {
	slog.WarnContext(ctx, msgYaCySearchFailed, slog.Any("error", err))
}
