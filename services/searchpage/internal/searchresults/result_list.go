package searchresults

const ResultsPerPage = 10

type ResultList struct {
	SourceReports   map[string]SourceReport
	Results         []MergedResult
	OrderingFailure bool
}

type Page struct {
	Results     []MergedResult
	HasNextPage bool
}

func (l ResultList) LacksPart() bool {
	for _, report := range l.SourceReports {
		if report.State == SourceFailure {
			return true
		}
	}
	return l.OrderingFailure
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
