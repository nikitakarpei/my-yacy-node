package trustedserviceprograms

import "time"

type ProgramVersion struct {
	Commit  string    `json:"commit"`
	BuiltAt time.Time `json:"builtAt"`
}
