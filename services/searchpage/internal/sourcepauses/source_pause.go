// Package sourcepauses owns the time until which a source is not asked. Searches of one source run
// at the same time, so a pause only becomes longer: a search that asks for a shorter one, or for
// none, leaves it as it is.
package sourcepauses

import (
	"sync"
	"time"
)

type Clock interface {
	Now() time.Time
}

type SourcePause struct {
	end   time.Time
	clock Clock
	mutex sync.Mutex
}

func New(clock Clock) *SourcePause {
	return &SourcePause{clock: clock}
}

func (p *SourcePause) End() (time.Time, bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.end, p.clock.Now().Before(p.end)
}

func (p *SourcePause) LastAtLeast(duration time.Duration) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if end := p.clock.Now().Add(duration); end.After(p.end) {
		p.end = end
	}
}
