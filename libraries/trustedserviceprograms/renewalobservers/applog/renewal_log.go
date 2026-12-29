// Package applog writes each renewal of a service program and each failure of one to the
// application log.
package applog

import (
	"context"
	"log/slog"

	"github.com/nikitakarpei/yacy-rwi-node/trustedserviceprograms"
)

const (
	msgKeptProgramUnread       = "kept service program unread, fetching it again"
	msgProgramsUnlisted        = "service programs not listed, kept program not renewed"
	msgProgramNotKept          = "published service program not kept"
	msgOtherProgramsNotRemoved = "other programs of the service not removed"
	msgProgramRenewed          = "service program renewed"
)

type RenewalLog struct{}

func (RenewalLog) KeptProgramUnread(ctx context.Context, service string, cause error) {
	slog.WarnContext(ctx, msgKeptProgramUnread,
		slog.String("service", service), slog.Any("error", cause))
}

func (RenewalLog) ProgramsUnlisted(ctx context.Context, service string, cause error) {
	slog.WarnContext(ctx, msgProgramsUnlisted,
		slog.String("service", service), slog.Any("error", cause))
}

func (RenewalLog) ProgramNotKept(ctx context.Context, tag string, cause error) {
	slog.WarnContext(ctx, msgProgramNotKept, slog.String("tag", tag), slog.Any("error", cause))
}

func (RenewalLog) OtherProgramsNotRemoved(ctx context.Context, service string, cause error) {
	slog.WarnContext(ctx, msgOtherProgramsNotRemoved,
		slog.String("service", service), slog.Any("error", cause))
}

func (RenewalLog) ProgramRenewed(
	ctx context.Context,
	service string,
	version trustedserviceprograms.ProgramVersion,
) {
	slog.DebugContext(ctx, msgProgramRenewed,
		slog.String("service", service), slog.String("commit", version.Commit))
}
