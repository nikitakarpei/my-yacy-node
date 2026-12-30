// Package sourcenotices words what a reader must know about the sources that did not give all
// their results to a search.
package sourcenotices

import (
	"fmt"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

const (
	NoChosenSourceText = "Every source here needs its shortcut in the query."
	pauseEndLayout     = "2006-01-02 15:04 UTC"
)

type SourceNotice struct {
	SourceName string
	Text       string
}

func NoticesFor(
	reports []searchresults.SourceReport,
	offeredSources []searchqueries.OfferedSource,
) []SourceNotice {
	var notices []SourceNotice
	for _, report := range reports {
		sourceName := searchqueries.SourceNameOf(report.Shortcut, offeredSources)
		if text := textFor(sourceName, report); text != "" {
			notices = append(notices, SourceNotice{SourceName: sourceName, Text: text})
		}
	}
	return notices
}

func textFor(sourceName string, report searchresults.SourceReport) string {
	switch report.State {
	case searchresults.SourceIncomplete:
		return fmt.Sprintf("Got only a part of the results of %s.", sourceName)
	case searchresults.SourceFailed:
		return fmt.Sprintf("Failed to search %s.", sourceName)
	case searchresults.SourcePaused:
		return fmt.Sprintf(
			"Search of %s is paused until %s.",
			sourceName, report.PauseEnd.UTC().Format(pauseEndLayout),
		)
	case searchresults.SourceComplete:
		return ""
	}
	return ""
}
