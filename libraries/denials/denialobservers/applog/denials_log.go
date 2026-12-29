// Package applog writes each failure to read or keep the denials to the application log.
package applog

import (
	"context"
	"log/slog"
)

const (
	msgDenialsUnread  = "denials unread, using the last ones"
	msgCacheUnread    = "cache of denials unread"
	msgCacheUnwritten = "cache of denials not written"
)

type DenialsLog struct{}

func (DenialsLog) DenialsUnread(ctx context.Context, cause error) {
	slog.WarnContext(ctx, msgDenialsUnread, slog.Any("error", cause))
}

func (DenialsLog) CacheUnread(ctx context.Context, cause error) {
	slog.WarnContext(ctx, msgCacheUnread, slog.Any("error", cause))
}

func (DenialsLog) CacheUnwritten(ctx context.Context, cause error) {
	slog.WarnContext(ctx, msgCacheUnwritten, slog.Any("error", cause))
}
