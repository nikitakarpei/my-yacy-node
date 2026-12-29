// Package keptresultlists keeps the result list of a search for a while, so that every page comes
// from the same list and only the first look at a search asks its sources. Equal searches at the
// same moment share one list. The first page asks again for what failed before; later pages do not.
package keptresultlists

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

const keySeparator = "\x00"

type SourceSearch interface {
	ResultListFor(
		ctx context.Context,
		search searchqueries.Search,
		earlierReports map[string]searchresults.SourceReport,
	) searchresults.ResultList
}

type Clock interface {
	Now() time.Time
}

type KeptResultLists struct {
	sourceSearch SourceSearch
	clock        Clock
	lists        map[string]*keptList
	lifetime     time.Duration
	listLimit    int
	mutex        sync.Mutex
}

type keptList struct {
	expiry   time.Time
	listMade chan struct{}
	list     searchresults.ResultList
}

func New(
	sourceSearch SourceSearch,
	lifetime time.Duration,
	listLimit int,
	clock Clock,
) *KeptResultLists {
	return &KeptResultLists{
		sourceSearch: sourceSearch,
		clock:        clock,
		lists:        map[string]*keptList{},
		lifetime:     lifetime,
		listLimit:    listLimit,
	}
}

func (l *KeptResultLists) ListFor(
	ctx context.Context,
	search searchqueries.Search,
) searchresults.ResultList {
	kept := l.startedListFor(ctx, search)
	select {
	case <-kept.listMade:
		return kept.list
	case <-ctx.Done():
		return searchresults.ResultList{}
	}
}

func (l *KeptResultLists) startedListFor(
	ctx context.Context,
	search searchqueries.Search,
) *keptList {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.dropExpiredLists()
	key := keyOf(search)
	kept, isKept := l.lists[key]
	if isKept && (!search.IsFirstPage() || !kept.hasFailure()) {
		return kept
	}
	newList := &keptList{listMade: make(chan struct{}), expiry: l.clock.Now().Add(l.lifetime)}
	var earlierReports map[string]searchresults.SourceReport
	if isKept {
		newList.expiry = kept.expiry
		earlierReports = kept.list.SourceReports
	} else if len(l.lists) >= l.listLimit {
		l.dropOldestList()
	}
	l.lists[key] = newList
	go func() {
		defer close(newList.listMade)
		newList.list = l.sourceSearch.ResultListFor(
			context.WithoutCancel(ctx),
			search,
			earlierReports,
		)
	}()
	return newList
}

func (l *KeptResultLists) dropExpiredLists() {
	now := l.clock.Now()
	for key, kept := range l.lists {
		if !now.Before(kept.expiry) {
			delete(l.lists, key)
		}
	}
}

func keyOf(search searchqueries.Search) string {
	parts := []string{search.Language}
	for _, shortcut := range search.Shortcuts {
		parts = append(parts, string(shortcut))
	}
	return strings.Join(append(append(parts, ""), search.Words...), keySeparator)
}

func (l *keptList) hasFailure() bool {
	select {
	case <-l.listMade:
		return l.list.HasFailure()
	default:
		return false
	}
}

func (l *KeptResultLists) dropOldestList() {
	var oldestKey string
	var oldestExpiry time.Time
	for key, kept := range l.lists {
		if oldestExpiry.IsZero() || kept.expiry.Before(oldestExpiry) {
			oldestKey, oldestExpiry = key, kept.expiry
		}
	}
	delete(l.lists, oldestKey)
}
