// Package searchresults merges the rankings that the sources of one search give into the page
// that a person sees. Each source ranks from its first result down to the end of the last page. A
// result scores by reciprocal rank fusion over the sources that hold its address, and the merged
// list shows each address once, the highest score first. A page is one cut of that list.
package searchresults

import (
	"cmp"
	"slices"
)

const (
	ResultsPerPage     = 10
	SourceRankingDepth = lastPageNumber * ResultsPerPage
	lastPageNumber     = 5
	rankConstant       = 60
)

type Result struct {
	Title           string
	URL             string
	Snippet         string
	PublicationDate string
}

type SourceRanking []Result

type Page struct {
	Results     []Result
	HasNextPage bool
}

func PageFrom(sourceRankings []SourceRanking, pageNumber int) Page {
	if pageNumber > lastPageNumber {
		return Page{}
	}
	mergedResults := mergedFrom(sourceRankings)
	start := min((pageNumber-1)*ResultsPerPage, len(mergedResults))
	end := min(start+ResultsPerPage, len(mergedResults))
	return Page{
		Results:     mergedResults[start:end],
		HasNextPage: pageNumber < lastPageNumber && len(mergedResults) > end,
	}
}

func mergedFrom(sourceRankings []SourceRanking) []Result {
	scores := map[string]float64{}
	resultsByAddress := map[string]Result{}
	var urls []string
	for _, sourceRanking := range sourceRankings {
		for index, result := range sourceRanking {
			if _, seen := resultsByAddress[result.URL]; !seen {
				resultsByAddress[result.URL] = result
				urls = append(urls, result.URL)
			}
			scores[result.URL] += 1 / float64(rankConstant+index+1)
		}
	}
	slices.SortStableFunc(urls, func(first, second string) int {
		return cmp.Compare(scores[second], scores[first])
	})
	mergedResults := make([]Result, 0, len(urls))
	for _, resultURL := range urls {
		mergedResults = append(mergedResults, resultsByAddress[resultURL])
	}
	return mergedResults
}
