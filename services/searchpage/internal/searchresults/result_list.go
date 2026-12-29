package searchresults

type ResultList struct {
	SourceReports   map[string]SourceReport
	Results         []MergedResult
	OrderingFailure bool
}

type ListPage struct {
	Results     []MergedResult
	HasNextPage bool
}

func (l ResultList) PageAt(pageNumber int) ListPage {
	amountOfPages := (len(l.Results) + ResultsPerPage - 1) / ResultsPerPage
	if pageNumber > amountOfPages {
		return ListPage{}
	}
	start := (pageNumber - 1) * ResultsPerPage
	end := min(start+ResultsPerPage, len(l.Results))
	return ListPage{Results: l.Results[start:end], HasNextPage: pageNumber < amountOfPages}
}
