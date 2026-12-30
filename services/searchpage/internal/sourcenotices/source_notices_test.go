package sourcenotices_test

import (
	"slices"
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcenotices"
)

func TestEachSourceThatDidNotGiveAllItsResultsHasANotice(t *testing.T) {
	notices := sourcenotices.NoticesFor(
		[]searchresults.SourceReport{
			{Shortcut: "a", State: searchresults.SourceComplete},
			{Shortcut: "b", State: searchresults.SourceIncomplete},
			{Shortcut: "c", State: searchresults.SourceFailed},
			{
				Shortcut: "d",
				State:    searchresults.SourcePaused,
				PauseEnd: time.Date(2026, 5, 4, 15, 4, 0, 0, time.UTC),
			},
		},
		[]searchqueries.OfferedSource{
			{Shortcut: "a", Name: "A"},
			{Shortcut: "b", Name: "B"},
			{Shortcut: "c", Name: "C"},
			{Shortcut: "d", Name: "D"},
		},
	)

	wantedNotices := []sourcenotices.SourceNotice{
		{SourceName: "B", Text: "Got only a part of the results of B."},
		{SourceName: "C", Text: "Failed to search C."},
		{SourceName: "D", Text: "Search of D is paused until 2026-05-04 15:04 UTC."},
	}
	if !slices.Equal(notices, wantedNotices) {
		t.Errorf("notices = %v, want %v", notices, wantedNotices)
	}
}
