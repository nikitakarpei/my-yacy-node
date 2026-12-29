package searchpages

import (
	"fmt"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

const (
	noSourceNotice = "No source searches without its operator. Add a source operator to the query."
	pauseEndLayout = "2006-01-02 15:04 UTC"
)

func operatorMeaningOf(source OfferedSource) string {
	if source.Explicit {
		return fmt.Sprintf("only %s, which no search without this operator asks", source.Name)
	}
	return "only " + source.Name
}

func noticesFor(sources []OfferedSource, reports []searchresults.SourceReport) []string {
	if len(sources) == 0 {
		return []string{noSourceNotice}
	}
	var notices []string
	for index, report := range reports {
		if notice := noticeFor(sources[index].Name, report); notice != "" {
			notices = append(notices, notice)
		}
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
