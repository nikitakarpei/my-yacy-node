// Package applog reports to the service log the orders of results that searchpage refused.
package applog

import (
	"context"
	"log/slog"
)

const msgOrderRefused = "order of results refused"

type PluginOrderingLog struct{}

func (PluginOrderingLog) OrderRefused(ctx context.Context, err error) {
	slog.WarnContext(ctx, msgOrderRefused, slog.Any("error", err))
}
