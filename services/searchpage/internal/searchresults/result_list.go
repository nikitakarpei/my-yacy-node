package searchresults

import "slices"

const ResultsPerPage = 10

type ResultList struct {
	SourceReports   []SourceReport
	Results         []MergedResult
	OrderingFailure bool
}

type Page struct {
	Results     []MergedResult
	HasNextPage bool
}

func (l ResultList) HasFailure() bool {
	return l.OrderingFailure || slices.ContainsFunc(l.SourceReports, SourceReport.IsUnanswered)
}

func (l ResultList) PageAt(pageNumber int) Page {
	amountOfPages := (len(l.Results) + ResultsPerPage - 1) / ResultsPerPage
	if pageNumber > amountOfPages {
		return Page{}
	}
	start := (pageNumber - 1) * ResultsPerPage
	end := min(start+ResultsPerPage, len(l.Results))
	return Page{Results: l.Results[start:end], HasNextPage: pageNumber < amountOfPages}
}
