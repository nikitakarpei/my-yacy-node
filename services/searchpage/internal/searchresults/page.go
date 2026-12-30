package searchresults

const EntriesPerPage = 10

type Page[Entry any] struct {
	Entries     []Entry
	HasNextPage bool
}

func PageAt[Entry any](pageNumber int, entries []Entry) Page[Entry] {
	amountOfPages := (len(entries) + EntriesPerPage - 1) / EntriesPerPage
	if pageNumber > amountOfPages {
		return Page[Entry]{}
	}
	start := (pageNumber - 1) * EntriesPerPage
	end := min(start+EntriesPerPage, len(entries))
	return Page[Entry]{Entries: entries[start:end], HasNextPage: pageNumber < amountOfPages}
}
