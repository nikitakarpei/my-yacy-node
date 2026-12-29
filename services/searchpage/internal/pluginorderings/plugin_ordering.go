// Package pluginorderings puts the merged results of a search in the order that an ordering plugin
// gives. An answer that does not name each result exactly once is no order, and the results stay
// as they were.
package pluginorderings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/orderingcontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginacceptance"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

var (
	errAmountOfResults = errors.New("the order has another number of results")
	errResultIndex     = errors.New("the order repeats a result or names an unknown one")
)

type Observer interface {
	OrderRefused(ctx context.Context, err error)
}

type PluginOrdering struct {
	program  pluginacceptance.PluginProgram
	observer Observer
	settings json.RawMessage
}

func New(
	program pluginacceptance.PluginProgram,
	settings json.RawMessage,
	observer Observer,
) *PluginOrdering {
	return &PluginOrdering{program: program, settings: settings, observer: observer}
}

func (o *PluginOrdering) AcceptPlugin(ctx context.Context, sources []string) error {
	return pluginacceptance.Accept(
		ctx,
		o.program,
		pluginacceptance.Contract{
			Kind:     orderingcontract.Kind,
			Versions: []int{orderingcontract.Version},
		},
		orderingcontract.Configuration{Settings: o.settings, Sources: sources},
	)
}

func (o *PluginOrdering) OrderedResultsFor(
	ctx context.Context,
	search searchqueries.Search,
	mergedResults []searchresults.MergedResult,
) ([]searchresults.MergedResult, bool) {
	if len(mergedResults) == 0 {
		return mergedResults, true
	}
	var resultOrder orderingcontract.ResultOrder
	if !o.program.Run(ctx, orderingcontract.OrderResultsCommand, orderingcontract.SearchResults{
		Settings: o.settings,
		Search:   orderingcontract.Search{Words: search.Words, Language: search.Language},
		Results:  contractResultsFrom(mergedResults),
	}, &resultOrder) {
		return mergedResults, false
	}
	orderedResults, err := orderedResultsFrom(mergedResults, resultOrder.Order)
	if err != nil {
		o.observer.OrderRefused(ctx, err)
		return mergedResults, false
	}
	return orderedResults, true
}

func contractResultsFrom(mergedResults []searchresults.MergedResult) []orderingcontract.Result {
	results := make([]orderingcontract.Result, 0, len(mergedResults))
	for _, mergedResult := range mergedResults {
		result := orderingcontract.Result{Address: mergedResult.Address}
		for _, placement := range mergedResult.Placements {
			result.Placements = append(result.Placements, orderingcontract.Placement{
				Source:          placement.Source,
				Position:        placement.Position,
				Title:           placement.Result.Title,
				Snippet:         placement.Result.Snippet,
				PublicationDate: placement.Result.PublicationDate,
			})
		}
		results = append(results, result)
	}
	return results
}

func orderedResultsFrom(
	mergedResults []searchresults.MergedResult,
	order []int,
) ([]searchresults.MergedResult, error) {
	if len(order) != len(mergedResults) {
		return nil, fmt.Errorf(
			"%w: %d, want %d",
			errAmountOfResults,
			len(order),
			len(mergedResults),
		)
	}
	orderedResults := make([]searchresults.MergedResult, 0, len(order))
	taken := make([]bool, len(order))
	for _, index := range order {
		if index < 0 || index >= len(mergedResults) || taken[index] {
			return nil, fmt.Errorf("%w: %d", errResultIndex, index)
		}
		taken[index] = true
		orderedResults = append(orderedResults, mergedResults[index])
	}
	return orderedResults, nil
}
