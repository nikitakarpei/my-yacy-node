package searchpages

import (
	"fmt"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

const (
	noSourceNotice        = "Every source here needs its shortcut in the query."
	orderingFailureNotice = "Failed to order the results."
	pauseEndLayout        = "2006-01-02 15:04 UTC"
)

func limitingMeaningOf(source searchqueries.OfferedSource) string {
	return "only " + source.Name
}

func addingMeaningOf(source searchqueries.OfferedSource) string {
	if !source.Explicit {
		return ""
	}
	return fmt.Sprintf("also %s, which is searched only with its shortcut", source.Name)
}

func noticesFor(
	offeredSources []searchqueries.OfferedSource,
	resultList searchresults.ResultList,
) []string {
	if len(resultList.SourceReports) == 0 {
		return []string{noSourceNotice}
	}
	var notices []string
	for _, report := range resultList.SourceReports {
		if notice := noticeFor(sourceNameOf(report, offeredSources), report); notice != "" {
			notices = append(notices, notice)
		}
	}
	if resultList.OrderingFailure {
		notices = append(notices, orderingFailureNotice)
	}
	return notices
}

func sourceNameOf(
	report searchresults.SourceReport,
	offeredSources []searchqueries.OfferedSource,
) string {
	for _, source := range offeredSources {
		if source.Shortcut == report.Shortcut {
			return source.Name
		}
	}
	return report.Shortcut
}

func noticeFor(sourceName string, report searchresults.SourceReport) string {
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
