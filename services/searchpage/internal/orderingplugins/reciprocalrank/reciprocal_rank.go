// Package reciprocalrank is the ordering plugin that scores a result by reciprocal rank fusion: each
// source that gave the result adds its weight, divided by a constant plus the position of the
// result. The highest score comes first, and equal scores keep the order they came in.
package reciprocalrank

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/orderingcontract"
)

const (
	rankConstant  = 60
	defaultWeight = 1.0
)

type ReciprocalRank struct{}

type weightSettings struct {
	Weights map[string]float64 `json:"weights"`
}

func (ReciprocalRank) ConfigurationFailureOf(
	configuration orderingcontract.Configuration,
) string {
	settings, err := settingsFrom(configuration.Settings)
	if err != nil {
		return err.Error()
	}
	for _, source := range slices.Sorted(maps.Keys(settings.Weights)) {
		if !slices.Contains(configuration.Sources, source) {
			return fmt.Sprintf("weights name %q, which is not a source", source)
		}
		if settings.Weights[source] <= 0 {
			return fmt.Sprintf("the weight of %q must be above 0", source)
		}
	}
	return ""
}

func settingsFrom(document json.RawMessage) (weightSettings, error) {
	var settings weightSettings
	if len(document) == 0 {
		return settings, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&settings); err != nil {
		return weightSettings{}, fmt.Errorf("read the settings: %w", err)
	}
	return settings, nil
}

func (ReciprocalRank) OrderOf(searchResults orderingcontract.SearchResults) []int {
	settings, _ := settingsFrom(searchResults.Settings)
	order := make([]int, len(searchResults.Results))
	scores := make([]float64, len(searchResults.Results))
	for index, result := range searchResults.Results {
		order[index] = index
		scores[index] = settings.scoreOf(result)
	}
	slices.SortStableFunc(order, func(first, second int) int {
		return cmp.Compare(scores[second], scores[first])
	})
	return order
}

func (s weightSettings) scoreOf(result orderingcontract.Result) float64 {
	score := 0.0
	for _, placement := range result.Placements {
		weight, weighted := s.Weights[placement.Source]
		if !weighted {
			weight = defaultWeight
		}
		score += weight / float64(rankConstant+placement.Position)
	}
	return score
}
