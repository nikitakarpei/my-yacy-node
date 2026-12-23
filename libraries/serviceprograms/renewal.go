package serviceprograms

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
	ErrOldBuild           = errors.New("the build is not newer than the accepted ones")
	ErrWithdrawnBuild     = errors.New("the build is withdrawn")
	ErrUnknownWithdrawals = errors.New("the withdrawn builds were never read")
	ErrOtherProgram       = errors.New("the downloaded program is not the attested one")
)

type Clock interface {
	Now() time.Time
	Sleep(ctx context.Context, d time.Duration) error
}

type WithdrawnBuilds interface {
	Refresh(ctx context.Context, now time.Time)
	ReadAt() time.Time
	Includes(service, commit string) bool
}

type Renewal struct {
	kept               *keptProgram
	workflow           buildWorkflow
	oldestAcceptedTime time.Time
	withdrawnBuilds    WithdrawnBuilds
	provenanceVerifier trustedappreleases.ProvenanceVerifier
	releaseSource      ReleaseSource
	clock              Clock
	observer           RenewalObserver
}

func New( //nolint:revive // argument-limit: each argument is one collaborator of the renewal.
	ctx context.Context,
	service string,
	directory string,
	oldestAcceptedTime time.Time,
	withdrawnBuilds WithdrawnBuilds,
	provenanceVerifier trustedappreleases.ProvenanceVerifier,
	releaseSource ReleaseSource,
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
		withdrawnBuilds:    withdrawnBuilds,
		provenanceVerifier: provenanceVerifier,
		releaseSource:      releaseSource,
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
	r.withdrawnBuilds.Refresh(ctx, r.clock.Now())
	releases, err := r.releaseSource.ReleasesNewestFirst(ctx)
	if err != nil {
		r.observer.ReleasesUnlisted(ctx, r.workflow.service, err)

		return false
	}
	r.keepNewestOf(ctx, releases)
	_, runnable := r.RunnableProgram()

	return runnable
}

func (r *Renewal) keepNewestOf(ctx context.Context, releases []ProgramRelease) {
	for _, release := range releases {
		if r.keeps(release) {
			return
		}
		build, err := r.keep(ctx, release)
		if err == nil {
			r.observer.ProgramRenewed(ctx, r.workflow.service, build)
			r.removeOtherBuilds(ctx)

			return
		}
		r.observer.ReleaseNotKept(ctx, release.Tag, err)
	}
}

func (r *Renewal) keeps(release ProgramRelease) bool {
	kept, found := r.kept.program()

	return found && release.Tag == r.workflow.service+"-"+shortened(kept.Build.Commit)
}

func shortened(commit string) string {
	return commit[:min(len(commit), tagCommitLength)]
}

func (r *Renewal) keep(ctx context.Context, release ProgramRelease) (Build, error) {
	signedBundle, err := r.releaseSource.SignedBundleOf(ctx, release)
	if err != nil {
		return Build{}, err
	}
	build, err := r.acceptedBuildOf(release, signedBundle)
	if err != nil {
		return Build{}, err
	}
	program, err := r.releaseSource.ProgramOf(ctx, release)
	if err != nil {
		return Build{}, err
	}
	if sha256.Sum256(program) != release.ProgramDigest {
		return Build{}, ErrOtherProgram
	}

	return build, r.kept.replaceWith(build, program, signedBundle)
}

func (r *Renewal) acceptedBuildOf(release ProgramRelease, signedBundle []byte) (Build, error) {
	provenance, err := r.provenanceVerifier.ProvenanceOf(signedBundle, release.ProgramDigest)
	if err != nil {
		return Build{}, fmt.Errorf("verify the provenance of the program: %w", err)
	}
	build, err := r.workflow.buildFrom(provenance)
	if err != nil {
		return Build{}, err
	}
	kept, _ := r.kept.program()
	if !build.AttestedAt.After(kept.Build.AttestedAt) {
		return Build{}, ErrOldBuild
	}

	return build, r.reasonAgainstRunning(build)
}

func (r *Renewal) reasonAgainstRunning(build Build) error {
	switch {
	case build.AttestedAt.Before(r.oldestAcceptedTime):
		return ErrOldBuild
	case r.withdrawnBuilds.ReadAt().IsZero():
		return ErrUnknownWithdrawals
	case r.withdrawnBuilds.Includes(r.workflow.service, build.Commit):
		return ErrWithdrawnBuild
	default:
		return nil
	}
}

func (r *Renewal) removeOtherBuilds(ctx context.Context) {
	if err := r.kept.removeOtherBuilds(); err != nil {
		r.observer.OtherBuildsNotRemoved(ctx, r.workflow.service, err)
	}
}

func (r *Renewal) RunnableProgram() (program Program, runnable bool) {
	kept, found := r.kept.program()
	if !found || r.reasonAgainstRunning(kept.Build) != nil {
		return Program{}, false
	}

	return kept, true
}
