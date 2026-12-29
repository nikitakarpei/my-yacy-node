package heldresultlists_test

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/heldresultlists"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
	"github.com/nikitakarpei/yacy-rwi-node/wallclock"
)

const (
	lifetime  = time.Minute
	listLimit = 2
)

type countingLists struct {
	earlierReports []map[string]searchresults.SourceReport
	states         []searchresults.SourceState
	searchTime     time.Duration
	mutex          sync.Mutex
}

func (l *countingLists) ListFor(
	ctx context.Context,
	_ searchqueries.Search,
	earlierReports map[string]searchresults.SourceReport,
) searchresults.ResultList {
	select {
	case <-ctx.Done():
	case <-time.After(l.searchTime):
	}
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.earlierReports = append(l.earlierReports, earlierReports)
	report := searchresults.SourceReport{}
	if made := len(l.earlierReports); made <= len(l.states) {
		report.State = l.states[made-1]
	}
	return searchresults.ResultList{
		Results: []searchresults.MergedResult{
			{URL: fmt.Sprintf("http://list/%d", len(l.earlierReports))},
		},
		SourceReports: map[string]searchresults.SourceReport{"ct": report},
	}
}

func heldListsOver(lists *countingLists) *heldresultlists.HeldResultLists {
	return heldresultlists.New(lists, lifetime, listLimit, wallclock.Clock{})
}

func searchOf(query string, pageNumber string) searchqueries.Search {
	return searchqueries.SearchFrom(
		query, pageNumber, []searchqueries.OfferedSource{{Shortcut: "ct"}, {Shortcut: "ya"}},
	)
}

func (l *countingLists) assertMade(t *testing.T, want int) {
	t.Helper()
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if len(l.earlierReports) != want {
		t.Errorf("made %d lists, want %d", len(l.earlierReports), want)
	}
}

func TestEveryPageOfASearchComesFromOneListUntilItExpires(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lists := &countingLists{}
		heldLists := heldListsOver(lists)

		firstPage := heldLists.ListFor(t.Context(), searchOf("yacy", "1"))
		time.Sleep(lifetime - time.Second)
		secondPage := heldLists.ListFor(t.Context(), searchOf("yacy", "2"))
		lists.assertMade(t, 1)
		time.Sleep(time.Second)
		heldLists.ListFor(t.Context(), searchOf("yacy", "2"))
		lists.assertMade(t, 2)

		if !reflect.DeepEqual(firstPage, secondPage) {
			t.Errorf("lists = %+v and %+v, want the same", firstPage, secondPage)
		}
	})
}

func TestSearchesThatDifferShareNoList(t *testing.T) {
	lists := &countingLists{}
	heldLists := heldresultlists.New(lists, lifetime, 10, wallclock.Clock{})
	queries := []string{"yacy", "yacy :de", "!ct yacy", "yacy peer", "ct yacy"}

	for _, query := range queries {
		heldLists.ListFor(t.Context(), searchOf(query, ""))
	}

	lists.assertMade(t, len(queries))
}

func TestEqualSearchesAtTheSameMomentShareAListThatOutlivesItsStarter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lists := &countingLists{searchTime: 10 * time.Second}
		heldLists := heldListsOver(lists)
		starterContext, starterLeaves := context.WithCancel(t.Context())
		var starterList, otherList searchresults.ResultList
		var searches sync.WaitGroup

		searches.Go(func() {
			starterList = heldLists.ListFor(starterContext, searchOf("yacy", ""))
		})
		synctest.Wait()
		searches.Go(func() { otherList = heldLists.ListFor(t.Context(), searchOf("yacy", "")) })
		synctest.Wait()
		starterLeaves()
		searches.Wait()

		lists.assertMade(t, 1)
		if len(starterList.Results) != 0 || len(otherList.Results) != 1 {
			t.Errorf("lists = %+v and %+v, want one for who stayed", starterList, otherList)
		}
	})
}

func TestOnlyTheFirstPageAsksAgainForWhatFailed(t *testing.T) {
	lists := &countingLists{states: []searchresults.SourceState{
		searchresults.SourceFailed, searchresults.SourceIncomplete,
	}}
	heldLists := heldListsOver(lists)

	heldLists.ListFor(t.Context(), searchOf("yacy", "1"))
	heldLists.ListFor(t.Context(), searchOf("yacy", "2"))
	lists.assertMade(t, 1)
	heldLists.ListFor(t.Context(), searchOf("yacy", "1"))
	lists.assertMade(t, 2)
	heldLists.ListFor(t.Context(), searchOf("yacy", "1"))
	lists.assertMade(t, 2)

	if earlier := lists.earlierReports[1]["ct"]; earlier.State != searchresults.SourceFailed {
		t.Errorf("earlier report = %+v, want the failure", earlier)
	}
}

func TestTheOldestListLeavesWhenThereAreTooMany(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lists := &countingLists{}
		heldLists := heldListsOver(lists)
		for _, query := range []string{"first", "second", "third"} {
			heldLists.ListFor(t.Context(), searchOf(query, ""))
			time.Sleep(time.Second)
		}

		heldLists.ListFor(t.Context(), searchOf("second", ""))
		heldLists.ListFor(t.Context(), searchOf("third", ""))
		lists.assertMade(t, 3)
		heldLists.ListFor(t.Context(), searchOf("first", ""))
		lists.assertMade(t, 4)
	})
}
