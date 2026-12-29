package orderingprogram_test

import (
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/orderingcontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/orderingprogram"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/plugincommands"
)

type reversingPlugin struct{}

func (reversingPlugin) ConfigurationFailureOf(
	configuration orderingcontract.Configuration,
) string {
	return "refused " + strings.Join(configuration.Sources, " and ")
}

func (reversingPlugin) OrderOf(searchResults orderingcontract.SearchResults) []int {
	var order []int
	for index := len(searchResults.Results) - 1; index >= 0; index-- {
		order = append(order, index)
	}
	return order
}

func TestCommandsOfAnswerTheOrderingContract(t *testing.T) {
	for command, documents := range map[string]struct{ input, output string }{
		"describe": {
			`{}`, `{"kind":"ordering","contract_version":1}`,
		},
		"check_configuration": {
			`{"sources":["ct","ya"]}`, `{"failure":"refused ct and ya"}`,
		},
		"order_results": {
			`{"results":[{"address":"http://a"},{"address":"http://b"}]}`, `{"order":[1,0]}`,
		},
	} {
		t.Run(command, func(t *testing.T) {
			var output strings.Builder
			err := plugincommands.Run(
				orderingprogram.CommandsOf(reversingPlugin{}),
				[]string{command},
				strings.NewReader(documents.input),
				&output,
			)
			if err != nil || strings.TrimSpace(output.String()) != documents.output {
				t.Errorf("output = %s, %v, want %s", output.String(), err, documents.output)
			}
		})
	}
}
