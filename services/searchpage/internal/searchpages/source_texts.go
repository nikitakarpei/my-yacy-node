package searchpages

import (
	"fmt"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

const (
	noSourceNotice        = "No source searches without its operator. Add a source operator to the query."
	orderingFailureNotice = "Failed to order the results."
	pauseEndLayout        = "2006-01-02 15:04 UTC"
)

func operatorMeaningOf(source OfferedSource) string {
	if source.Explicit {
		return fmt.Sprintf("only %s, which no search without this operator asks", source.Name)
	}
	return "only " + source.Name
}

func noticesFor(offeredSources []OfferedSource, resultList searchresults.ResultList) []string {
	if len(resultList.SourceReports) == 0 {
		return []string{noSourceNotice}
	}
	var notices []string
	for _, source := range offeredSources {
		report, searched := resultList.SourceReports[source.Shortcut]
		if notice := noticeFor(source.Name, report); searched && notice != "" {
			notices = append(notices, notice)
		}
	}
	if resultList.OrderingFailure {
		notices = append(notices, orderingFailureNotice)
	}
	return notices
}

func noticeFor(sourceName string, report searchresults.SourceReport) string {
	switch report.State {
	case searchresults.PartOfResults:
		return fmt.Sprintf("Got only a part of the results of %s.", sourceName)
	case searchresults.SourceFailure:
		return fmt.Sprintf("Failed to search %s.", sourceName)
	case searchresults.SourcePause:
		return fmt.Sprintf(
			"Search of %s is paused until %s.",
			sourceName, report.PauseEnd.UTC().Format(pauseEndLayout),
		)
	case searchresults.AllResults:
		return ""
	}
	return ""
}
