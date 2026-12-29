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
	msgResultsDropped     = "source gave results without a web address"
)

type PluginSourceLog struct {
	source string
}

func For(source string) PluginSourceLog {
	return PluginSourceLog{source: source}
}

func (l PluginSourceLog) SourceFailed(ctx context.Context, failure string) {
	slog.WarnContext(ctx, msgSourceFailed,
		slog.String("source", l.source), slog.String("failure", failure))
}

func (l PluginSourceLog) SourceGaveOnlyPart(ctx context.Context, failure string) {
	slog.WarnContext(ctx, msgSourceGaveOnlyPart,
		slog.String("source", l.source), slog.String("failure", failure))
}

func (l PluginSourceLog) ResultsDropped(ctx context.Context, count int) {
	slog.WarnContext(ctx, msgResultsDropped,
		slog.String("source", l.source), slog.Int("count", count))
}
