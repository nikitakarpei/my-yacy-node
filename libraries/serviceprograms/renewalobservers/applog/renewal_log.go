// Package applog writes each renewal of a service program, each failure of one, and each failure
// to read the withdrawn builds to the application log.
package applog

import (
	"context"
	"log/slog"

	"github.com/nikitakarpei/yacy-rwi-node/serviceprograms"
)

const (
	msgKeptProgramUnread     = "kept service program unread, fetching it again"
	msgReleasesUnlisted      = "service program releases not listed, program not renewed"
	msgReleaseNotKept        = "service program release not kept"
	msgOtherBuildsNotRemoved = "other builds of the service program not removed"
	msgProgramRenewed        = "service program renewed"
	msgWithdrawnBuildsUnread = "withdrawn builds unread, using the last list"
	msgCacheUnread           = "cache of withdrawn builds unread"
	msgCacheUnwritten        = "cache of withdrawn builds not written"
)

type RenewalLog struct{}

func (RenewalLog) KeptProgramUnread(ctx context.Context, service string, cause error) {
	slog.WarnContext(ctx, msgKeptProgramUnread,
		slog.String("service", service), slog.Any("error", cause))
}

func (RenewalLog) ReleasesUnlisted(ctx context.Context, service string, cause error) {
	slog.WarnContext(ctx, msgReleasesUnlisted,
		slog.String("service", service), slog.Any("error", cause))
}

func (RenewalLog) ReleaseNotKept(ctx context.Context, tag string, cause error) {
	slog.WarnContext(ctx, msgReleaseNotKept, slog.String("tag", tag), slog.Any("error", cause))
}

func (RenewalLog) OtherBuildsNotRemoved(ctx context.Context, service string, cause error) {
	slog.WarnContext(ctx, msgOtherBuildsNotRemoved,
		slog.String("service", service), slog.Any("error", cause))
}

func (RenewalLog) ProgramRenewed(
	ctx context.Context,
	service string,
	build serviceprograms.Build,
) {
	slog.DebugContext(ctx, msgProgramRenewed,
		slog.String("service", service), slog.String("commit", build.Commit))
}

type WithdrawnBuildsLog struct{}

func (WithdrawnBuildsLog) WithdrawnBuildsUnread(ctx context.Context, cause error) {
	slog.WarnContext(ctx, msgWithdrawnBuildsUnread, slog.Any("error", cause))
}

func (WithdrawnBuildsLog) CacheUnread(ctx context.Context, cause error) {
	slog.WarnContext(ctx, msgCacheUnread, slog.Any("error", cause))
}

func (WithdrawnBuildsLog) CacheUnwritten(ctx context.Context, cause error) {
	slog.WarnContext(ctx, msgCacheUnwritten, slog.Any("error", cause))
}
