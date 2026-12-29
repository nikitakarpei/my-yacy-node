package trustedserviceprograms_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/trustedappreleases"
	"github.com/nikitakarpei/yacy-rwi-node/trustedserviceprograms"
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

func TestTheNewestProgramIsKept(t *testing.T) {
	device := newDevice(t)
	device.publish(firstCommit, epoch)
	device.publish(secondCommit, epoch.Add(time.Hour))

	device.renewOnce(t)

	device.assertRuns(t, secondCommit)
	if len(device.source.programsAsked) != 1 {
		t.Errorf("programs asked = %v, want one", device.source.programsAsked)
	}
}

func TestAKeptProgramRunsAfterARestartWithoutGitHub(t *testing.T) {
	device := newDevice(t)
	device.publish(firstCommit, epoch)
	device.renewOnce(t)
	device.source.listCause = errUnreachable

	device.renewOnce(t)

	device.assertRuns(t, firstCommit)
	if !errors.Is(device.observer.unlistedCause, errUnreachable) {
		t.Errorf("unlisted cause = %v, want %v", device.observer.unlistedCause, errUnreachable)
	}
}

func TestAKeptProgramIsNotFetchedAgain(t *testing.T) {
	device := newDevice(t)
	device.publish(firstCommit, epoch)

	device.renewOnce(t)
	device.renewOnce(t)

	if len(device.source.programsAsked) != 1 {
		t.Errorf("programs asked = %v, want one", device.source.programsAsked)
	}
}

func TestANewerProgramReplacesTheKeptProgram(t *testing.T) {
	device := newDevice(t)
	device.publish(firstCommit, epoch)
	device.renewOnce(t)
	device.publish(secondCommit, epoch.Add(time.Hour))

	device.renewOnce(t)

	device.assertRuns(t, secondCommit)
	if _, err := os.Stat(filepath.Join(device.directory, firstCommit)); !os.IsNotExist(err) {
		t.Errorf("the first program is still on the device: %v", err)
	}
}

func TestAProgramBuiltBeforeTheKeptOneIsRefused(t *testing.T) {
	device := newDevice(t)
	device.publish(firstCommit, epoch)
	device.renewOnce(t)
	device.publish(secondCommit, epoch.Add(-time.Minute))

	device.renewOnce(t)

	device.assertRuns(t, firstCommit)
	device.assertRefused(t, secondCommit, trustedserviceprograms.ErrOldProgram)
}

func TestAProgramOlderThanTheAppIsRefused(t *testing.T) {
	device := newDevice(t)
	device.publish(firstCommit, device.oldestAcceptedTime.Add(-time.Second))

	device.renewOnce(t)

	device.assertRunsNothing(t)
	device.assertRefused(t, firstCommit, trustedserviceprograms.ErrOldProgram)
}

func TestADeniedProgramIsRefusedForTheNextOne(t *testing.T) {
	device := newDevice(t)
	device.publish(firstCommit, epoch)
	device.publish(secondCommit, epoch.Add(time.Hour))
	device.denials.builtAt = []time.Time{epoch.Add(time.Hour)}

	device.renewOnce(t)

	device.assertRuns(t, firstCommit)
	device.assertRefused(t, secondCommit, trustedserviceprograms.ErrDeniedProgram)
}

func TestADeniedKeptProgramRunsNoMoreAndNoOlderOneReplacesIt(t *testing.T) {
	device := newDevice(t)
	device.publish(firstCommit, epoch)
	device.publish(secondCommit, epoch.Add(time.Hour))
	device.renewOnce(t)
	device.denials.builtAt = []time.Time{epoch.Add(time.Hour)}

	device.renewOnce(t)

	device.assertRunsNothing(t)
	device.publish(thirdCommit, epoch.Add(2*time.Hour))
	device.renewOnce(t)
	device.assertRuns(t, thirdCommit)
}

func TestWithoutReadDenialsNoProgramIsKept(t *testing.T) {
	device := newDevice(t)
	device.publish(firstCommit, epoch)
	device.denials.unread = true

	device.renewOnce(t)

	device.assertRunsNothing(t)
	device.assertRefused(t, firstCommit, trustedserviceprograms.ErrUnreadDenials)
}

func TestAProgramOfAnotherProvenanceIsRefused(t *testing.T) {
	for name, test := range map[string]struct {
		change func(*trustedappreleases.Provenance)
		reason error
	}{
		"other repository": {func(p *trustedappreleases.Provenance) { p.RepositoryID = "1" }, trustedserviceprograms.ErrOtherRepository},
		"other owner":      {func(p *trustedappreleases.Provenance) { p.OwnerID = "1" }, trustedserviceprograms.ErrOtherOwner},
		"other branch":     {func(p *trustedappreleases.Provenance) { p.Ref = "refs/heads/other" }, trustedserviceprograms.ErrOtherBranch},
		"other service": {func(p *trustedappreleases.Provenance) {
			p.WorkflowAddress = workflowAddressOf("pagescrape")
		}, trustedserviceprograms.ErrOtherWorkflow},
		"self-hosted runner": {func(p *trustedappreleases.Provenance) { p.Runner = "self-hosted" }, trustedserviceprograms.ErrSelfHostedRunner},
		"private repository": {func(p *trustedappreleases.Provenance) { p.Visibility = "private" }, trustedserviceprograms.ErrPrivateRepository},
	} {
		device := newDevice(t)
		device.publish(firstCommit, epoch)
		provenance := device.provenances[firstCommit]
		test.change(&provenance)
		device.provenances[firstCommit] = provenance

		device.renewOnce(t)

		device.assertRunsNothing(t)
		device.assertRefused(t, firstCommit, test.reason)
		if len(device.source.programsAsked) != 0 {
			t.Errorf("%s: the refused program was downloaded", name)
		}
	}
}

func TestAnUnverifiedProgramIsRefused(t *testing.T) {
	device := newDevice(t)
	device.publish(firstCommit, epoch)
	delete(device.provenances, firstCommit)

	device.renewOnce(t)

	device.assertRunsNothing(t)
	device.assertRefused(t, firstCommit, errUnverified)
}

func TestAProgramThatIsNotTheAttestedOneIsRefused(t *testing.T) {
	device := newDevice(t)
	device.publish(firstCommit, epoch)
	device.source.programs[tagOf(firstCommit)] = []byte("another program")

	device.renewOnce(t)

	device.assertRunsNothing(t)
	device.assertRefused(t, firstCommit, trustedserviceprograms.ErrOtherProgram)
}

func TestAProgramThatCannotBeDownloadedIsNotKept(t *testing.T) {
	for name, forget := range map[string]func(fakeProgramSource, string){
		"bundle":  func(s fakeProgramSource, tag string) { delete(s.bundles, tag) },
		"program": func(s fakeProgramSource, tag string) { delete(s.programs, tag) },
	} {
		device := newDevice(t)
		device.publish(firstCommit, epoch)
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
	device.publish(firstCommit, epoch)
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

func TestAnUnreadableKeptVersionIsFetchedAgain(t *testing.T) {
	device := newDevice(t)
	device.publish(firstCommit, epoch)
	if err := os.WriteFile(
		filepath.Join(device.directory, "kept-version.json"), []byte("{"), 0o600,
	); err != nil {
		t.Fatal(err)
	}

	device.renewOnce(t)

	device.assertRuns(t, firstCommit)
	if device.observer.unreadCause == nil {
		t.Error("the unreadable kept version was not reported")
	}
}

func TestARenewalRepeatsEachDayAndSoonerWithoutARunnableProgram(t *testing.T) {
	device := newDevice(t)
	device.publish(firstCommit, epoch)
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
