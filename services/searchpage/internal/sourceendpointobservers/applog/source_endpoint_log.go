// Package applog reports to the service log the requests to a source that got no answer.
package applog

import (
	"context"
	"log/slog"
)

const msgRequestFailed = "source request failed"

type SourceEndpointLog struct {
	source string
}

func For(source string) SourceEndpointLog {
	return SourceEndpointLog{source: source}
}

func (l SourceEndpointLog) RequestFailed(ctx context.Context, reason string, err error) {
	slog.WarnContext(ctx, msgRequestFailed,
		slog.String("source", l.source), slog.String("reason", reason), slog.Any("error", err))
}
