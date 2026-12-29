// Package heldresultlists keeps the result list of a search for a while, so that every page comes
// from the same list and only the first look at a search asks its sources. Equal searches at the
// same moment share one list. The first page asks again for what failed before; later pages do not.
package heldresultlists

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

const keySeparator = "\x00"

type ResultLists interface {
	ListFor(
		ctx context.Context,
		search searchqueries.Search,
		earlierReports map[string]searchresults.SourceReport,
	) searchresults.ResultList
}

type Clock interface {
	Now() time.Time
}

type HeldResultLists struct {
	resultLists ResultLists
	clock       Clock
	lists       map[string]*heldList
	lifetime    time.Duration
	limit       int
	mutex       sync.Mutex
}

type heldList struct {
	expiry time.Time
	made   chan struct{}
	list   searchresults.ResultList
}

func New(
	resultLists ResultLists,
	lifetime time.Duration,
	limit int,
	clock Clock,
) *HeldResultLists {
	return &HeldResultLists{
		resultLists: resultLists,
		clock:       clock,
		lists:       map[string]*heldList{},
		lifetime:    lifetime,
		limit:       limit,
	}
}

func (h *HeldResultLists) ListFor(
	ctx context.Context,
	search searchqueries.Search,
) searchresults.ResultList {
	held := h.heldListFor(ctx, search)
	select {
	case <-held.made:
		return held.list
	case <-ctx.Done():
		return searchresults.ResultList{}
	}
}

func (h *HeldResultLists) heldListFor(
	ctx context.Context,
	search searchqueries.Search,
) *heldList {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.dropExpiredLists()
	key := keyOf(search)
	held, isHeld := h.lists[key]
	if isHeld && (!search.IsFirstPage() || !held.hasFailure()) {
		return held
	}
	newList := &heldList{made: make(chan struct{}), expiry: h.clock.Now().Add(h.lifetime)}
	var earlierReports map[string]searchresults.SourceReport
	if isHeld {
		newList.expiry = held.expiry
		earlierReports = held.list.SourceReports
	} else if len(h.lists) >= h.limit {
		h.dropOldestList()
	}
	h.lists[key] = newList
	go func() {
		defer close(newList.made)
		newList.list = h.resultLists.ListFor(context.WithoutCancel(ctx), search, earlierReports)
	}()
	return newList
}

func (h *HeldResultLists) dropExpiredLists() {
	now := h.clock.Now()
	for key, held := range h.lists {
		if !now.Before(held.expiry) {
			delete(h.lists, key)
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

func (l *heldList) hasFailure() bool {
	select {
	case <-l.made:
		return l.list.HasFailure()
	default:
		return false
	}
}

func (h *HeldResultLists) dropOldestList() {
	var oldestKey string
	var oldestExpiry time.Time
	for key, held := range h.lists {
		if oldestExpiry.IsZero() || held.expiry.Before(oldestExpiry) {
			oldestKey, oldestExpiry = key, held.expiry
		}
	}
	delete(h.lists, oldestKey)
}
