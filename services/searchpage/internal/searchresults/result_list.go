package searchresults

import "slices"

type ResultList struct {
	SourceReports   []SourceReport
	Results         []MergedResult
	OrderingFailure bool
}

func (l ResultList) HasFailure() bool {
	return l.OrderingFailure || slices.ContainsFunc(l.SourceReports, SourceReport.IsUnanswered)
}

func (l ResultList) PageAt(pageNumber int) Page[MergedResult] {
	return PageAt(pageNumber, l.Results)
}
