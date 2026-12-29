package searchresults

import "time"

type SourceState int

const (
	SourceComplete SourceState = iota
	SourceIncomplete
	SourceFailed
	SourcePaused
)

type SourceReport struct {
	PauseEnd time.Time
	Results  []Result
	State    SourceState
}
