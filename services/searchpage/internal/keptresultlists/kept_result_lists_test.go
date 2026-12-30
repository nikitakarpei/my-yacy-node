package keptresultlists_test

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/keptresultlists"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
	"github.com/nikitakarpei/yacy-rwi-node/wallclock"
)

const (
	lifetime  = time.Minute
	listLimit = 2
)

type countingSourceSearch struct {
	earlierReports [][]searchresults.SourceReport
	states         []searchresults.SourceState
	searchTime     time.Duration
	mutex          sync.Mutex
}

func (s *countingSourceSearch) ResultListFor(
	ctx context.Context,
	_ searchqueries.Search,
	earlierReports []searchresults.SourceReport,
) searchresults.ResultList {
	select {
	case <-ctx.Done():
	case <-time.After(s.searchTime):
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.earlierReports = append(s.earlierReports, earlierReports)
	report := searchresults.SourceReport{}
	if made := len(s.earlierReports); made <= len(s.states) {
		report.State = s.states[made-1]
	}
	return searchresults.ResultList{
		Results: []searchresults.MergedResult{
			{URL: fmt.Sprintf("http://list/%d", len(s.earlierReports))},
		},
		SourceReports: []searchresults.SourceReport{report},
	}
}

func keptListsOver(sourceSearch *countingSourceSearch) *keptresultlists.KeptResultLists {
	return keptresultlists.New(sourceSearch, lifetime, listLimit, wallclock.Clock{})
}

func searchOf(query string, pageNumber string) searchqueries.Search {
	return searchqueries.SearchFrom(
		query, pageNumber, []searchqueries.OfferedSource{{Shortcut: "ct"}, {Shortcut: "ya"}},
	)
}

func (l *countingSourceSearch) assertMade(t *testing.T, want int) {
	t.Helper()
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if len(l.earlierReports) != want {
		t.Errorf("made %d lists, want %d", len(l.earlierReports), want)
	}
}

func TestEveryPageOfASearchComesFromOneListUntilItExpires(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sourceSearch := &countingSourceSearch{}
		keptLists := keptListsOver(sourceSearch)

		firstPage := keptLists.ListFor(t.Context(), searchOf("yacy", "1"))
		time.Sleep(lifetime - time.Second)
		secondPage := keptLists.ListFor(t.Context(), searchOf("yacy", "2"))
		sourceSearch.assertMade(t, 1)
		time.Sleep(time.Second)
		keptLists.ListFor(t.Context(), searchOf("yacy", "2"))
		sourceSearch.assertMade(t, 2)

		if !reflect.DeepEqual(firstPage, secondPage) {
			t.Errorf("lists = %+v and %+v, want the same", firstPage, secondPage)
		}
	})
}

func TestSearchesThatDifferShareNoList(t *testing.T) {
	sourceSearch := &countingSourceSearch{}
	keptLists := keptresultlists.New(sourceSearch, lifetime, 10, wallclock.Clock{})
	queries := []string{
		"yacy",
		"yacy :de",
		"yacy site:example.com",
		"!ct yacy",
		"yacy peer",
		"ct yacy",
	}

	for _, query := range queries {
		keptLists.ListFor(t.Context(), searchOf(query, ""))
	}

	sourceSearch.assertMade(t, len(queries))
}

func TestEqualSearchesAtTheSameMomentShareAListThatOutlivesItsStarter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sourceSearch := &countingSourceSearch{searchTime: 10 * time.Second}
		keptLists := keptListsOver(sourceSearch)
		starterContext, starterLeaves := context.WithCancel(t.Context())
		var starterList, otherList searchresults.ResultList
		var searches sync.WaitGroup

		searches.Go(func() {
			starterList = keptLists.ListFor(starterContext, searchOf("yacy", ""))
		})
		synctest.Wait()
		searches.Go(func() { otherList = keptLists.ListFor(t.Context(), searchOf("yacy", "")) })
		synctest.Wait()
		starterLeaves()
		searches.Wait()

		sourceSearch.assertMade(t, 1)
		if len(starterList.Results) != 0 || len(otherList.Results) != 1 {
			t.Errorf("lists = %+v and %+v, want one for who stayed", starterList, otherList)
		}
	})
}

func TestOnlyTheFirstPageAsksAgainForAnUnansweredSource(t *testing.T) {
	for name, state := range map[string]searchresults.SourceState{
		"failed": searchresults.SourceFailed, "paused": searchresults.SourcePaused,
	} {
		t.Run(name, func(t *testing.T) {
			sourceSearch := &countingSourceSearch{
				states: []searchresults.SourceState{state, searchresults.SourceIncomplete},
			}
			keptLists := keptListsOver(sourceSearch)

			keptLists.ListFor(t.Context(), searchOf("yacy", "1"))
			keptLists.ListFor(t.Context(), searchOf("yacy", "2"))
			sourceSearch.assertMade(t, 1)
			keptLists.ListFor(t.Context(), searchOf("yacy", "1"))
			sourceSearch.assertMade(t, 2)
			keptLists.ListFor(t.Context(), searchOf("yacy", "1"))
			sourceSearch.assertMade(t, 2)

			if earlier := sourceSearch.earlierReports[1][0]; earlier.State != state {
				t.Errorf("earlier report = %+v, want the state %v", earlier, state)
			}
		})
	}
}

func TestTheOldestListLeavesWhenThereAreTooMany(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sourceSearch := &countingSourceSearch{}
		keptLists := keptListsOver(sourceSearch)
		for _, query := range []string{"first", "second", "third"} {
			keptLists.ListFor(t.Context(), searchOf(query, ""))
			time.Sleep(time.Second)
		}

		keptLists.ListFor(t.Context(), searchOf("second", ""))
		keptLists.ListFor(t.Context(), searchOf("third", ""))
		sourceSearch.assertMade(t, 3)
		keptLists.ListFor(t.Context(), searchOf("first", ""))
		sourceSearch.assertMade(t, 4)
	})
}
