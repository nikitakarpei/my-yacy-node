package serviceprograms

import "context"

type RenewalObserver interface {
	KeptProgramUnread(ctx context.Context, service string, cause error)
	ReleasesUnlisted(ctx context.Context, service string, cause error)
	ReleaseNotKept(ctx context.Context, tag string, cause error)
	OtherBuildsNotRemoved(ctx context.Context, service string, cause error)
	ProgramRenewed(ctx context.Context, service string, build Build)
}
