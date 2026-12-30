package htmlresults

import (
	"fmt"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcenotices"
)

const orderingFailureNotice = "Failed to order the results."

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
		return []string{sourcenotices.NoChosenSourceText}
	}
	var notices []string
	for _, notice := range sourcenotices.NoticesFor(resultList.SourceReports, offeredSources) {
		notices = append(notices, notice.Text)
	}
	if resultList.OrderingFailure {
		notices = append(notices, orderingFailureNotice)
	}
	return notices
}
