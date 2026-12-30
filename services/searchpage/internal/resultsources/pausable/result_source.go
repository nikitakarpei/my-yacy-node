// Package pausable does not ask a source while the source is paused. A failed source can ask for a
// pause. Searches of one source run at the same time, so a pause only becomes longer: a search
// that asks for a shorter one, or for none, leaves it as it is.
package pausable

import (
	"context"
	"sync"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

type AskedSource interface {
	ReportFor(ctx context.Context, search searchqueries.Search) searchresults.SourceReport
}

type Clock interface {
	Now() time.Time
}

type ResultSource struct {
	askedSource AskedSource
	clock       Clock
	pauseEnd    time.Time
	mutex       sync.Mutex
}

func New(askedSource AskedSource, clock Clock) *ResultSource {
	return &ResultSource{askedSource: askedSource, clock: clock}
}

func (s *ResultSource) ReportFor(
	ctx context.Context,
	search searchqueries.Search,
) searchresults.SourceReport {
	if pauseEnd, paused := s.currentPauseEnd(); paused {
		return searchresults.SourceReport{State: searchresults.SourcePaused, PauseEnd: pauseEnd}
	}
	report := s.askedSource.ReportFor(ctx, search)
	s.pauseForAtLeast(report.AskedPause)
	return report
}

func (s *ResultSource) currentPauseEnd() (time.Time, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.pauseEnd, s.clock.Now().Before(s.pauseEnd)
}

func (s *ResultSource) pauseForAtLeast(duration time.Duration) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if end := s.clock.Now().Add(duration); end.After(s.pauseEnd) {
		s.pauseEnd = end
	}
}
