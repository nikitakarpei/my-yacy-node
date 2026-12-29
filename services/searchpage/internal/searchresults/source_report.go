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
	Shortcut string
	Results  []Result
	State    SourceState
}
