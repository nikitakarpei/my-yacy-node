package sourcepauses_test

import (
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcepauses"
)

type adjustableClock struct{ now time.Time }

func (c *adjustableClock) Now() time.Time { return c.now }

func TestEndGivesThePauseUntilItIsOver(t *testing.T) {
	clock := &adjustableClock{now: time.Unix(1000, 0)}
	pause := sourcepauses.New(clock)

	if _, paused := pause.End(); paused {
		t.Error("a new source is paused")
	}
	pause.LastAtLeast(30 * time.Second)
	clock.now = time.Unix(1029, 0)
	if end, paused := pause.End(); !paused || !end.Equal(time.Unix(1030, 0)) {
		t.Errorf("End = %v, %v, want a pause until 1030", end.Unix(), paused)
	}
	clock.now = time.Unix(1030, 0)
	if _, paused := pause.End(); paused {
		t.Error("the source is still paused at the end of the pause")
	}
}

func TestLastAtLeastNeverShortensThePause(t *testing.T) {
	pause := sourcepauses.New(&adjustableClock{now: time.Unix(1000, 0)})

	pause.LastAtLeast(60 * time.Second)
	pause.LastAtLeast(0)
	pause.LastAtLeast(10 * time.Second)

	if end, paused := pause.End(); !paused || !end.Equal(time.Unix(1060, 0)) {
		t.Errorf("End = %v, %v, want the longest pause", end.Unix(), paused)
	}
}
