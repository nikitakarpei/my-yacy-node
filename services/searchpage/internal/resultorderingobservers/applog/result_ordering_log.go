// Package applog reports to the service log the orders of results that searchpage refused.
package applog

import (
	"context"
	"log/slog"
)

const msgOrderRefused = "order of results refused"

type ResultOrderingLog struct{}

func (ResultOrderingLog) OrderRefused(ctx context.Context, err error) {
	slog.WarnContext(ctx, msgOrderRefused, slog.Any("error", err))
}
