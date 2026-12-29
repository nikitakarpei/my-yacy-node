package sourceprogram_test

import (
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/plugincommands"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcecontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceprogram"
)

type echoingPlugin struct{}

func (echoingPlugin) ConfigurationFailureOf(configuration sourcecontract.Configuration) string {
	return "refused " + configuration.Address
}

func (echoingPlugin) RequestsFor(
	progress sourcecontract.SearchProgress,
) []sourcecontract.Request {
	return []sourcecontract.Request{{Method: "GET", Path: "/" + progress.Search.Text()}}
}

func (echoingPlugin) FindingsFrom(
	progress sourcecontract.SearchProgress,
) sourcecontract.Findings {
	return sourcecontract.Findings{Failure: string(progress.Answers[0][0].Body)}
}

func TestCommandsOfAnswerTheSourceContract(t *testing.T) {
	for command, documents := range map[string]struct{ input, output string }{
		"describe": {
			`{}`, `{"kind":"source","contract_version":1}`,
		},
		"check_configuration": {
			`{"address":"http://a.example"}`, `{"failure":"refused http://a.example"}`,
		},
		"plan_requests": {
			`{"search":{"words":["a","b"]}}`, `{"requests":[{"method":"GET","path":"/a b"}]}`,
		},
		"read_answers": {
			`{"answers":[[{"status":200,"body":"aGVsbG8="}]]}`, `{"failure":"hello","results":null}`,
		},
	} {
		t.Run(command, func(t *testing.T) {
			var output strings.Builder
			err := plugincommands.Run(
				sourceprogram.CommandsOf(echoingPlugin{}),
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
