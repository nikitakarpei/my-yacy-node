// Package amountlimited keeps only the first results of a source, up to a limit.
package amountlimited

import (
	"context"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

type AskedSource interface {
	ReportFor(ctx context.Context, search searchqueries.Search) searchresults.SourceReport
}

type ResultSource struct {
	askedSource AskedSource
	resultLimit int
}

func New(askedSource AskedSource, resultLimit int) *ResultSource {
	return &ResultSource{askedSource: askedSource, resultLimit: resultLimit}
}

func (s *ResultSource) ReportFor(
	ctx context.Context,
	search searchqueries.Search,
) searchresults.SourceReport {
	report := s.askedSource.ReportFor(ctx, search)
	report.Results = report.Results[:min(len(report.Results), s.resultLimit)]
	return report
}
