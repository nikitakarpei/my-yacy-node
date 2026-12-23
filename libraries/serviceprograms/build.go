package serviceprograms

import "time"

type Build struct {
	Commit     string    `json:"commit"`
	AttestedAt time.Time `json:"attestedAt"`
}
