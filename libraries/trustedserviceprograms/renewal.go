package trustedserviceprograms

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/trustedappreleases"
)

const (
	renewalInterval   = 24 * time.Hour
	firstRetryPause   = 5 * time.Second
	longestRetryPause = 10 * time.Minute
	tagCommitLength   = 12
)

var (
	ErrOldProgram    = errors.New("the program is not newer than the accepted ones")
	ErrDeniedProgram = errors.New("the program is denied")
	ErrUnreadDenials = errors.New("the denials were never read")
	ErrOtherProgram  = errors.New("the downloaded program is not the attested one")
)

type Clock interface {
	Now() time.Time
	Sleep(ctx context.Context, d time.Duration) error
}

type Denials interface {
	Refresh(ctx context.Context, now time.Time)
	ReadAt() time.Time
	DenyServiceProgram(service string, builtAt time.Time) bool
}

type Renewal struct {
	kept               *keptProgram
	workflow           buildWorkflow
	oldestAcceptedTime time.Time
	denials            Denials
	provenanceVerifier trustedappreleases.ProvenanceVerifier
	programSource      ProgramSource
	clock              Clock
	observer           RenewalObserver
}

func New( //nolint:revive // argument-limit: each argument is one collaborator of the renewal.
	ctx context.Context,
	service string,
	directory string,
	oldestAcceptedTime time.Time,
	denials Denials,
	provenanceVerifier trustedappreleases.ProvenanceVerifier,
	programSource ProgramSource,
	clock Clock,
	observer RenewalObserver,
) *Renewal {
	kept, err := openKeptProgram(directory)
	if err != nil {
		observer.KeptProgramUnread(ctx, service, err)
	}

	return &Renewal{
		kept:               kept,
		workflow:           buildWorkflow{service: service},
		oldestAcceptedTime: oldestAcceptedTime,
		denials:            denials,
		provenanceVerifier: provenanceVerifier,
		programSource:      programSource,
		clock:              clock,
		observer:           observer,
	}
}

func (r *Renewal) Run(ctx context.Context) {
	retryPause := firstRetryPause
	for {
		pause := renewalInterval
		if r.renewed(ctx) {
			retryPause = firstRetryPause
		} else {
			pause = retryPause
			retryPause = min(2*retryPause, longestRetryPause)
		}
		if err := r.clock.Sleep(ctx, pause); err != nil {
			return
		}
	}
}

func (r *Renewal) renewed(ctx context.Context) bool {
	r.denials.Refresh(ctx, r.clock.Now())
	programs, err := r.programSource.ProgramsNewestFirst(ctx)
	if err != nil {
		r.observer.ProgramsUnlisted(ctx, r.workflow.service, err)

		return false
	}
	r.keepNewestOf(ctx, programs)
	_, runnable := r.RunnableProgram()

	return runnable
}

func (r *Renewal) keepNewestOf(ctx context.Context, programs []PublishedProgram) {
	for _, published := range programs {
		if r.keeps(published) {
			return
		}
		version, err := r.keep(ctx, published)
		if err == nil {
			r.observer.ProgramRenewed(ctx, r.workflow.service, version)
			r.removeOtherPrograms(ctx)

			return
		}
		r.observer.ProgramNotKept(ctx, published.Tag, err)
	}
}

func (r *Renewal) keeps(published PublishedProgram) bool {
	kept, found := r.kept.program()

	return found && published.Tag == r.workflow.service+"-"+shortened(kept.Version.Commit)
}

func shortened(commit string) string {
	return commit[:min(len(commit), tagCommitLength)]
}

func (r *Renewal) keep(ctx context.Context, published PublishedProgram) (ProgramVersion, error) {
	signedBundle, err := r.programSource.SignedBundleOf(ctx, published)
	if err != nil {
		return ProgramVersion{}, err
	}
	version, err := r.acceptedVersionOf(published, signedBundle)
	if err != nil {
		return ProgramVersion{}, err
	}
	program, err := r.programSource.ProgramOf(ctx, published)
	if err != nil {
		return ProgramVersion{}, err
	}
	if sha256.Sum256(program) != published.Digest {
		return ProgramVersion{}, ErrOtherProgram
	}

	return version, r.kept.replaceWith(version, program, signedBundle)
}

func (r *Renewal) acceptedVersionOf(
	published PublishedProgram,
	signedBundle []byte,
) (ProgramVersion, error) {
	provenance, err := r.provenanceVerifier.ProvenanceOf(signedBundle, published.Digest)
	if err != nil {
		return ProgramVersion{}, fmt.Errorf("verify the provenance of the program: %w", err)
	}
	version, err := r.workflow.versionFrom(provenance)
	if err != nil {
		return ProgramVersion{}, err
	}
	kept, _ := r.kept.program()
	if !version.BuiltAt.After(kept.Version.BuiltAt) {
		return ProgramVersion{}, ErrOldProgram
	}

	return version, r.reasonAgainstRunning(version)
}

func (r *Renewal) reasonAgainstRunning(version ProgramVersion) error {
	switch {
	case version.BuiltAt.Before(r.oldestAcceptedTime):
		return ErrOldProgram
	case r.denials.ReadAt().IsZero():
		return ErrUnreadDenials
	case r.denials.DenyServiceProgram(r.workflow.service, version.BuiltAt):
		return ErrDeniedProgram
	default:
		return nil
	}
}

func (r *Renewal) removeOtherPrograms(ctx context.Context) {
	if err := r.kept.removeOtherPrograms(); err != nil {
		r.observer.OtherProgramsNotRemoved(ctx, r.workflow.service, err)
	}
}

func (r *Renewal) RunnableProgram() (program Program, runnable bool) {
	kept, found := r.kept.program()
	if !found || r.reasonAgainstRunning(kept.Version) != nil {
		return Program{}, false
	}

	return kept, true
}
