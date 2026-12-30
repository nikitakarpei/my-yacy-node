package pausable_test

import (
	"context"
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultsources/pausable"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

type fakeSource struct {
	duringFirstAsk func()
	askedPauses    []time.Duration
	asks           int
}

func (s *fakeSource) ReportFor(context.Context, searchqueries.Search) searchresults.SourceReport {
	askedPause := s.askedPauses[s.asks]
	s.asks++
	if s.asks == 1 && s.duringFirstAsk != nil {
		s.duringFirstAsk()
	}
	return searchresults.SourceReport{State: searchresults.SourceFailed, AskedPause: askedPause}
}

type adjustableClock struct{ now time.Time }

func (c *adjustableClock) Now() time.Time { return c.now }

func TestReportForDoesNotAskThePausedSourceUntilThePauseEnds(t *testing.T) {
	clock := &adjustableClock{now: time.Unix(1000, 0)}
	askedSource := &fakeSource{askedPauses: []time.Duration{30 * time.Second, 0, 0}}
	source := pausable.New(askedSource, clock)

	for _, step := range []struct {
		second int64
		want   searchresults.SourceState
		asks   int
	}{
		{second: 1000, want: searchresults.SourceFailed, asks: 1},
		{second: 1029, want: searchresults.SourcePaused, asks: 1},
		{second: 1030, want: searchresults.SourceFailed, asks: 2},
		{second: 1030, want: searchresults.SourceFailed, asks: 3},
	} {
		clock.now = time.Unix(step.second, 0)
		report := source.ReportFor(t.Context(), searchqueries.Search{})

		if report.State != step.want || askedSource.asks != step.asks {
			t.Errorf("at %d: state %v after %d asks, want %v after %d",
				step.second, report.State, askedSource.asks, step.want, step.asks)
		}
		if report.State == searchresults.SourcePaused &&
			!report.PauseEnd.Equal(time.Unix(1030, 0)) {
			t.Errorf("pause ends at %v, want 30 seconds after the failure", report.PauseEnd)
		}
	}
}

func TestAShorterPauseOfASearchAtTheSameTimeLeavesTheLongerOne(t *testing.T) {
	clock := &adjustableClock{now: time.Unix(1000, 0)}
	askedSource := &fakeSource{askedPauses: []time.Duration{10 * time.Second, time.Minute}}
	source := pausable.New(askedSource, clock)
	askedSource.duringFirstAsk = func() {
		source.ReportFor(t.Context(), searchqueries.Search{})
	}

	source.ReportFor(t.Context(), searchqueries.Search{})
	report := source.ReportFor(t.Context(), searchqueries.Search{})

	if report.State != searchresults.SourcePaused || !report.PauseEnd.Equal(time.Unix(1060, 0)) {
		t.Errorf("report = %+v, want the pause of one minute", report)
	}
}
