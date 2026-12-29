// Package orderingcontract holds the vocabulary between searchpage and its ordering plugins. A
// plugin gets the merged results of a search and gives the order that the page shows them in.
package orderingcontract

import "encoding/json"

const (
	Kind    = "ordering"
	Version = 1

	OrderResultsCommand = "order_results"
)

type Configuration struct {
	Settings json.RawMessage `json:"settings,omitempty"`
	Sources  []string        `json:"sources"`
}

type SearchResults struct {
	Settings json.RawMessage `json:"settings,omitempty"`
	Search   Search          `json:"search"`
	Results  []Result        `json:"results"`
}

type Search struct {
	Language string   `json:"language"`
	Words    []string `json:"words"`
}

type Result struct {
	Address    string      `json:"address"`
	Placements []Placement `json:"placements"`
}

type Placement struct {
	Source          string `json:"source"`
	Title           string `json:"title"`
	Snippet         string `json:"snippet"`
	PublicationDate string `json:"publication_date,omitempty"`
	Position        int    `json:"position"`
}

type ResultOrder struct {
	Order []int `json:"order"`
}
