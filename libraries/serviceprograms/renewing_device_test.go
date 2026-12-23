package serviceprograms_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/companionapp"
	"github.com/nikitakarpei/yacy-rwi-node/serviceprograms"
	"github.com/nikitakarpei/yacy-rwi-node/trustedappreleases"
)

const repositoryAddress = "https://github.com/nikitakarpei/my-yacy-node"

var (
	errUnverified = errors.New("the bundle does not verify")
	errStopped    = errors.New("the renewal is stopped")
)

type device struct {
	directory          string
	oldestAcceptedTime time.Time
	provenances        fakeProvenances
	withdrawn          *fakeWithdrawnBuilds
	source             *fakeReleaseSource
	clock              *fakeClock
	observer           *renewalEvents
	current            *serviceprograms.Renewal
}

func newDevice(t *testing.T) *device {
	t.Helper()

	return &device{
		directory:          t.TempDir(),
		oldestAcceptedTime: epoch.Add(-24 * time.Hour),
		provenances:        fakeProvenances{},
		withdrawn:          &fakeWithdrawnBuilds{},
		source: &fakeReleaseSource{
			bundles: map[string][]byte{}, programs: map[string][]byte{},
		},
	}
}

func (d *device) release(commit string, attestedAt time.Time) {
	program := programOf(commit)
	d.source.releases = slices.Insert(d.source.releases, 0, serviceprograms.ProgramRelease{
		Tag: tagOf(commit), ProgramDigest: sha256.Sum256(program),
	})
	d.source.bundles[tagOf(commit)] = []byte(commit)
	d.source.programs[tagOf(commit)] = program
	d.provenances[commit] = trustedappreleases.Provenance{
		AttestedAt:        attestedAt,
		WorkflowAddress:   workflowAddressOf(serviceprograms.Pagerwi),
		RepositoryAddress: repositoryAddress,
		RepositoryID:      companionapp.RepositoryID,
		OwnerID:           companionapp.OwnerID,
		Ref:               "refs/heads/main",
		Commit:            commit,
		Runner:            "github-hosted",
		Visibility:        "public",
	}
}

func programOf(commit string) []byte {
	return []byte("program of " + commit)
}

func tagOf(commit string) string {
	return serviceprograms.Pagerwi + "-" + commit[:12]
}

func workflowAddressOf(service string) string {
	return repositoryAddress + "/.github/workflows/build-" + service + ".yml@refs/heads/main"
}

func (d *device) renewOnce(t *testing.T) {
	t.Helper()
	d.renewal(t).Run(t.Context())
}

func (d *device) renewal(t *testing.T) *serviceprograms.Renewal {
	t.Helper()
	d.clock = &fakeClock{}
	d.observer = &renewalEvents{refusals: map[string]error{}}
	d.current = serviceprograms.New(
		t.Context(), serviceprograms.Pagerwi, d.directory, d.oldestAcceptedTime,
		d.withdrawn, d.provenances, d.source, d.clock, d.observer,
	)

	return d.current
}

func (d *device) assertRuns(t *testing.T, commit string) {
	t.Helper()
	program, runnable := d.current.RunnableProgram()
	if !runnable || program.Build.Commit != commit {
		t.Fatalf("program = %+v, %v, want the build %s", program, runnable, commit)
	}
	assertFileHolds(t, program.Path, programOf(commit))
	assertFileHolds(t, program.BundlePath, []byte(commit))
}

func assertFileHolds(t *testing.T, path string, want []byte) {
	t.Helper()
	content, err := os.ReadFile(path) //nolint:gosec // a temporary file.
	if err != nil || !slices.Equal(content, want) {
		t.Errorf("%s = %q, %v, want %q", path, content, err, want)
	}
}

func (d *device) assertRunsNothing(t *testing.T) {
	t.Helper()
	if program, runnable := d.current.RunnableProgram(); runnable {
		t.Errorf("program = %+v, want none", program)
	}
}

func (d *device) assertRefused(t *testing.T, commit string, reason error) {
	t.Helper()
	if refusal := d.observer.refusals[tagOf(commit)]; !errors.Is(refusal, reason) {
		t.Errorf("refusal of %s = %v, want %v", commit, refusal, reason)
	}
}

type fakeProvenances map[string]trustedappreleases.Provenance

func (p fakeProvenances) ProvenanceOf(
	signedBundle []byte,
	subject [sha256.Size]byte,
) (trustedappreleases.Provenance, error) {
	provenance, found := p[string(signedBundle)]
	if !found || subject != sha256.Sum256(programOf(provenance.Commit)) {
		return trustedappreleases.Provenance{}, errUnverified
	}

	return provenance, nil
}

type fakeWithdrawnBuilds struct {
	readAt  time.Time
	commits []string
	unread  bool
}

func (b *fakeWithdrawnBuilds) Refresh(_ context.Context, now time.Time) {
	if !b.unread {
		b.readAt = now
	}
}

func (b *fakeWithdrawnBuilds) ReadAt() time.Time {
	return b.readAt
}

func (b *fakeWithdrawnBuilds) Includes(service, commit string) bool {
	return service == serviceprograms.Pagerwi && slices.Contains(b.commits, commit)
}

type fakeReleaseSource struct {
	listCause     error
	releases      []serviceprograms.ProgramRelease
	bundles       map[string][]byte
	programs      map[string][]byte
	programsAsked []string
}

func (s *fakeReleaseSource) ReleasesNewestFirst(
	context.Context,
) ([]serviceprograms.ProgramRelease, error) {
	return s.releases, s.listCause
}

func (s *fakeReleaseSource) SignedBundleOf(
	_ context.Context,
	release serviceprograms.ProgramRelease,
) ([]byte, error) {
	return contentOf(s.bundles, release.Tag)
}

func (s *fakeReleaseSource) ProgramOf(
	_ context.Context,
	release serviceprograms.ProgramRelease,
) ([]byte, error) {
	s.programsAsked = append(s.programsAsked, release.Tag)

	return contentOf(s.programs, release.Tag)
}

func contentOf(contents map[string][]byte, tag string) ([]byte, error) {
	content, found := contents[tag]
	if !found {
		return nil, errUnreachable
	}

	return content, nil
}

type fakeClock struct {
	beforeWake func(pauses int)
	pauses     []time.Duration
	wakes      int
}

func (c *fakeClock) Now() time.Time {
	return epoch
}

func (c *fakeClock) Sleep(_ context.Context, d time.Duration) error {
	c.pauses = append(c.pauses, d)
	if len(c.pauses) > c.wakes {
		return errStopped
	}
	if c.beforeWake != nil {
		c.beforeWake(len(c.pauses))
	}

	return nil
}

type renewalEvents struct {
	unreadCause   error
	unlistedCause error
	refusals      map[string]error
	renewed       []serviceprograms.Build
}

func (e *renewalEvents) KeptProgramUnread(_ context.Context, _ string, cause error) {
	e.unreadCause = cause
}

func (e *renewalEvents) ReleasesUnlisted(_ context.Context, _ string, cause error) {
	e.unlistedCause = cause
}

func (e *renewalEvents) ReleaseNotKept(_ context.Context, tag string, cause error) {
	e.refusals[tag] = cause
}

func (e *renewalEvents) OtherBuildsNotRemoved(context.Context, string, error) {}

func (e *renewalEvents) ProgramRenewed(_ context.Context, _ string, build serviceprograms.Build) {
	e.renewed = append(e.renewed, build)
}
