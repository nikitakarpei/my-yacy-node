// Package searchresults merges the results that the sources of one search give into one list, and
// cuts the pages that a person sees from it. The list shows each URL once.
package searchresults

type Result struct {
	Title           string
	URL             string
	Snippet         string
	PublicationDate string
}
