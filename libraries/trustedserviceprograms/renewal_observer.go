package trustedserviceprograms

import "context"

type RenewalObserver interface {
	KeptProgramUnread(ctx context.Context, service string, cause error)
	ProgramsUnlisted(ctx context.Context, service string, cause error)
	ProgramNotKept(ctx context.Context, tag string, cause error)
	OtherProgramsNotRemoved(ctx context.Context, service string, cause error)
	ProgramRenewed(ctx context.Context, service string, version ProgramVersion)
}
