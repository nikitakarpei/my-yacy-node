package searchresults_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

func TestEachPageContinuesTheListOfThePageBefore(t *testing.T) {
	list := listOf(searchresults.EntriesPerPage + 3)

	firstPage := list.PageAt(1)
	secondPage := list.PageAt(2)

	shown := append(slices.Clone(firstPage.Entries), secondPage.Entries...)
	if got, want := mergedURLsOf(shown), mergedURLsOf(list.Results); len(
		firstPage.Entries,
	) != searchresults.EntriesPerPage || !slices.Equal(got, want) {
		t.Errorf("pages show %v, want %v", got, want)
	}
	if !firstPage.HasNextPage || secondPage.HasNextPage {
		t.Errorf("next pages = %t and %t, want only one after the first page",
			firstPage.HasNextPage, secondPage.HasNextPage)
	}
}

func TestAPageThatTheListFillsExactlyHasNoNextPage(t *testing.T) {
	if listOf(searchresults.EntriesPerPage).PageAt(1).HasNextPage {
		t.Error("page has a next page, want none after the last result")
	}
}

func TestAPagePastTheListIsEmpty(t *testing.T) {
	const largestPageNumber = int(^uint(0) >> 1)
	for _, page := range []searchresults.Page[searchresults.MergedResult]{
		listOf(1).PageAt(2), listOf(1).PageAt(largestPageNumber), listOf(0).PageAt(1),
	} {
		if len(page.Entries) != 0 || page.HasNextPage {
			t.Errorf("page = %+v, want an empty page", page)
		}
	}
}

func listOf(amountOfResults int) searchresults.ResultList {
	var list searchresults.ResultList
	for position := range amountOfResults {
		list.Results = append(list.Results, searchresults.MergedResult{
			URL: fmt.Sprintf("http://a.example/%d", position),
		})
	}
	return list
}
