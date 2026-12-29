package searchresults

import "time"

type SourceState int

const (
	AllResults SourceState = iota
	PartOfResults
	SourceFailure
	SourcePause
)

type SourceReport struct {
	PauseEnd time.Time
	Results  []Result
	State    SourceState
}
