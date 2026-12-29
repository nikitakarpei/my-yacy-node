package reciprocalrank_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/orderingcontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/orderingplugins/reciprocalrank"
)

var plugin = reciprocalrank.ReciprocalRank{}

func resultAt(positionsBySource map[string]int) orderingcontract.Result {
	var result orderingcontract.Result
	for source, position := range positionsBySource {
		result.Placements = append(
			result.Placements, orderingcontract.Placement{Source: source, Position: position},
		)
	}
	return result
}

func TestOrderOfPutsAResultOfTwoSourcesFirstAndKeepsTies(t *testing.T) {
	order := plugin.OrderOf(orderingcontract.SearchResults{Results: []orderingcontract.Result{
		resultAt(map[string]int{"ct": 2}),
		resultAt(map[string]int{"ct": 1}),
		resultAt(map[string]int{"ya": 1}),
		resultAt(map[string]int{"ct": 8, "ya": 15}),
	}})

	if want := []int{3, 1, 2, 0}; !slices.Equal(order, want) {
		t.Errorf("order = %v, want %v", order, want)
	}
}

func TestOrderOfRaisesTheResultsOfASourceWithALargerWeight(t *testing.T) {
	order := plugin.OrderOf(orderingcontract.SearchResults{
		Settings: []byte(`{"weights":{"ya":2}}`),
		Results: []orderingcontract.Result{
			resultAt(map[string]int{"ct": 1}), resultAt(map[string]int{"ya": 30}),
		},
	})

	if want := []int{1, 0}; !slices.Equal(order, want) {
		t.Errorf("order = %v, want %v", order, want)
	}
}

func TestConfigurationFailureOfAcceptsWeightsOfItsSources(t *testing.T) {
	for _, settings := range []string{"", `{}`, `{"weights":{"ct":0.5}}`} {
		if failure := plugin.ConfigurationFailureOf(orderingcontract.Configuration{
			Settings: []byte(settings), Sources: []string{"ct"},
		}); failure != "" {
			t.Errorf("settings %q were refused: %s", settings, failure)
		}
	}
}

func TestConfigurationFailureOfSaysWhatIsWrong(t *testing.T) {
	for settings, text := range map[string]string{
		`{"weight":{}}`:         "weight",
		`{"weights":{"br":1}}`:  `"br"`,
		`{"weights":{"ct":0}}`:  "above 0",
		`{"weights":{"ct":-1}}`: "above 0",
	} {
		failure := plugin.ConfigurationFailureOf(orderingcontract.Configuration{
			Settings: []byte(settings), Sources: []string{"ct"},
		})
		if !strings.Contains(failure, text) {
			t.Errorf("settings %s gave %q, want %q", settings, failure, text)
		}
	}
}
