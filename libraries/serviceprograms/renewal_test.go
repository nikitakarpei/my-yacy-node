package serviceprograms_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/serviceprograms"
	"github.com/nikitakarpei/yacy-rwi-node/trustedappreleases"
)

const (
	firstCommit  = "1111111111111111111111111111111111111111"
	secondCommit = "2222222222222222222222222222222222222222"
	thirdCommit  = "3333333333333333333333333333333333333333"
)

var (
	epoch          = time.Date(2026, time.December, 23, 12, 0, 0, 0, time.UTC)
	errUnreachable = errors.New("GitHub is unreachable")
)

func TestTheNewestReleaseIsKept(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, epoch)
	device.release(secondCommit, epoch.Add(time.Hour))

	device.renewOnce(t)

	device.assertRuns(t, secondCommit)
	if len(device.source.programsAsked) != 1 {
		t.Errorf("programs asked = %v, want one", device.source.programsAsked)
	}
}

func TestAKeptProgramRunsAfterARestartWithoutGitHub(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, epoch)
	device.renewOnce(t)
	device.source.listCause = errUnreachable

	device.renewOnce(t)

	device.assertRuns(t, firstCommit)
	if !errors.Is(device.observer.unlistedCause, errUnreachable) {
		t.Errorf("unlisted cause = %v, want %v", device.observer.unlistedCause, errUnreachable)
	}
}

func TestAKeptReleaseIsNotFetchedAgain(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, epoch)

	device.renewOnce(t)
	device.renewOnce(t)

	if len(device.source.programsAsked) != 1 {
		t.Errorf("programs asked = %v, want one", device.source.programsAsked)
	}
}

func TestANewerReleaseReplacesTheKeptProgram(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, epoch)
	device.renewOnce(t)
	device.release(secondCommit, epoch.Add(time.Hour))

	device.renewOnce(t)

	device.assertRuns(t, secondCommit)
	if _, err := os.Stat(filepath.Join(device.directory, firstCommit)); !os.IsNotExist(err) {
		t.Errorf("the first build is still on the device: %v", err)
	}
}

func TestAReleaseAttestedBeforeTheKeptOneIsRefused(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, epoch)
	device.renewOnce(t)
	device.release(secondCommit, epoch.Add(-time.Minute))

	device.renewOnce(t)

	device.assertRuns(t, firstCommit)
	device.assertRefused(t, secondCommit, serviceprograms.ErrOldBuild)
}

func TestAReleaseOlderThanTheAppIsRefused(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, device.oldestAcceptedTime.Add(-time.Second))

	device.renewOnce(t)

	device.assertRunsNothing(t)
	device.assertRefused(t, firstCommit, serviceprograms.ErrOldBuild)
}

func TestAWithdrawnReleaseIsRefusedForTheNextOne(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, epoch)
	device.release(secondCommit, epoch.Add(time.Hour))
	device.withdrawn.commits = []string{secondCommit}

	device.renewOnce(t)

	device.assertRuns(t, firstCommit)
	device.assertRefused(t, secondCommit, serviceprograms.ErrWithdrawnBuild)
}

func TestAWithdrawnKeptProgramRunsNoMoreAndNoOlderOneReplacesIt(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, epoch)
	device.release(secondCommit, epoch.Add(time.Hour))
	device.renewOnce(t)
	device.withdrawn.commits = []string{secondCommit}

	device.renewOnce(t)

	device.assertRunsNothing(t)
	device.release(thirdCommit, epoch.Add(2*time.Hour))
	device.renewOnce(t)
	device.assertRuns(t, thirdCommit)
}

func TestWithoutAReadListOfWithdrawnBuildsNoReleaseIsKept(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, epoch)
	device.withdrawn.unread = true

	device.renewOnce(t)

	device.assertRunsNothing(t)
	device.assertRefused(t, firstCommit, serviceprograms.ErrUnknownWithdrawals)
}

func TestAReleaseOfAnotherProvenanceIsRefused(t *testing.T) {
	for name, test := range map[string]struct {
		change func(*trustedappreleases.Provenance)
		reason error
	}{
		"other repository": {func(p *trustedappreleases.Provenance) { p.RepositoryID = "1" }, serviceprograms.ErrOtherRepository},
		"other owner":      {func(p *trustedappreleases.Provenance) { p.OwnerID = "1" }, serviceprograms.ErrOtherOwner},
		"other branch":     {func(p *trustedappreleases.Provenance) { p.Ref = "refs/heads/other" }, serviceprograms.ErrOtherBranch},
		"other service": {func(p *trustedappreleases.Provenance) {
			p.WorkflowAddress = workflowAddressOf("pagescrape")
		}, serviceprograms.ErrOtherWorkflow},
		"self-hosted runner": {func(p *trustedappreleases.Provenance) { p.Runner = "self-hosted" }, serviceprograms.ErrSelfHostedRunner},
		"private repository": {func(p *trustedappreleases.Provenance) { p.Visibility = "private" }, serviceprograms.ErrPrivateRepository},
	} {
		device := newDevice(t)
		device.release(firstCommit, epoch)
		provenance := device.provenances[firstCommit]
		test.change(&provenance)
		device.provenances[firstCommit] = provenance

		device.renewOnce(t)

		device.assertRunsNothing(t)
		device.assertRefused(t, firstCommit, test.reason)
		if len(device.source.programsAsked) != 0 {
			t.Errorf("%s: the program of a refused release was downloaded", name)
		}
	}
}

func TestAnUnverifiedReleaseIsRefused(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, epoch)
	delete(device.provenances, firstCommit)

	device.renewOnce(t)

	device.assertRunsNothing(t)
	device.assertRefused(t, firstCommit, errUnverified)
}

func TestAProgramThatIsNotTheAttestedOneIsRefused(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, epoch)
	device.source.programs[tagOf(firstCommit)] = []byte("another program")

	device.renewOnce(t)

	device.assertRunsNothing(t)
	device.assertRefused(t, firstCommit, serviceprograms.ErrOtherProgram)
}

func TestAReleaseThatCannotBeDownloadedIsNotKept(t *testing.T) {
	for name, forget := range map[string]func(fakeReleaseSource, string){
		"bundle":  func(s fakeReleaseSource, tag string) { delete(s.bundles, tag) },
		"program": func(s fakeReleaseSource, tag string) { delete(s.programs, tag) },
	} {
		device := newDevice(t)
		device.release(firstCommit, epoch)
		forget(*device.source, tagOf(firstCommit))

		device.renewOnce(t)

		device.assertRunsNothing(t)
		if !errors.Is(device.observer.refusals[tagOf(firstCommit)], errUnreachable) {
			t.Errorf("%s: refusals = %v", name, device.observer.refusals)
		}
	}
}

func TestAnUnwritableProgramIsNotKept(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, epoch)
	device.directory = filepath.Join(device.directory, "file", "directory")
	if err := os.WriteFile(filepath.Dir(device.directory), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	device.renewOnce(t)

	device.assertRunsNothing(t)
	if device.observer.refusals[tagOf(firstCommit)] == nil {
		t.Error("the unwritten program was not reported")
	}
}

func TestAnUnreadableKeptBuildIsFetchedAgain(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, epoch)
	if err := os.WriteFile(
		filepath.Join(device.directory, "kept-build.json"), []byte("{"), 0o600,
	); err != nil {
		t.Fatal(err)
	}

	device.renewOnce(t)

	device.assertRuns(t, firstCommit)
	if device.observer.unreadCause == nil {
		t.Error("the unreadable kept build was not reported")
	}
}

func TestARenewalRepeatsEachDayAndSoonerWithoutARunnableProgram(t *testing.T) {
	device := newDevice(t)
	device.release(firstCommit, epoch)
	device.source.listCause = errUnreachable
	renewal := device.renewal(t)
	clock := device.clock
	clock.beforeWake = func(pauses int) {
		if pauses == 10 {
			device.source.listCause = nil
		}
	}
	clock.wakes = 11

	renewal.Run(t.Context())

	want := []time.Duration{
		5 * time.Second, 10 * time.Second, 20 * time.Second, 40 * time.Second, 80 * time.Second,
		160 * time.Second, 320 * time.Second, 10 * time.Minute, 10 * time.Minute,
		10 * time.Minute, 24 * time.Hour, 24 * time.Hour,
	}
	if fmt.Sprint(clock.pauses) != fmt.Sprint(want) {
		t.Errorf("pauses = %v, want %v", clock.pauses, want)
	}
}
