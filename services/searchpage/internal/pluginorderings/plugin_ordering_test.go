package pluginorderings_test

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginorderings"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

type scriptedProgram struct {
	answers map[string]string
	inputs  map[string]string
}

func programAnswering(command, answer string) scriptedProgram {
	return scriptedProgram{
		answers: map[string]string{command: answer}, inputs: map[string]string{},
	}
}

func (p scriptedProgram) Run(_ context.Context, command string, input any, output any) bool {
	document, _ := json.Marshal(input)
	p.inputs[command] = string(document)
	return json.Unmarshal([]byte(p.answers[command]), output) == nil
}

type recordingObserver struct{ refusals []error }

func (o *recordingObserver) OrderRefused(_ context.Context, err error) {
	o.refusals = append(o.refusals, err)
}

var (
	search        = searchqueries.Search{Words: []string{"peer"}, Language: "de"}
	mergedResults = searchresults.MergedResultsFrom([]searchresults.SourceResults{
		{Source: "ct", Results: []searchresults.Result{
			{
				Title:           "A",
				Address:         "http://a",
				Snippet:         "s",
				PublicationDate: "2026-05-05T10:00:00Z",
			},
			{Address: "http://b"},
		}},
	})
)

func TestOrderedResultsForFollowsThePlugin(t *testing.T) {
	program := programAnswering("order_results", `{"order":[1,0]}`)

	orderedResults, ordered := pluginorderings.
		New(program, json.RawMessage(`{"weights":{}}`), &recordingObserver{}).
		OrderedResultsFor(t.Context(), search, mergedResults)

	if want := []searchresults.MergedResult{mergedResults[1], mergedResults[0]}; !ordered ||
		!reflect.DeepEqual(orderedResults, want) {
		t.Errorf("ordered results = %+v, %t, want %+v", orderedResults, ordered, want)
	}
	const wantInput = `{"settings":{"weights":{}},"search":{"language":"de","words":["peer"]},` +
		`"results":[{"address":"http://a","placements":[{"source":"ct","title":"A","snippet":"s",` +
		`"publication_date":"2026-05-05T10:00:00Z","position":1}]},{"address":"http://b",` +
		`"placements":[{"source":"ct","title":"","snippet":"","position":2}]}]}`
	if input := program.inputs["order_results"]; input != wantInput {
		t.Errorf("input = %s, want %s", input, wantInput)
	}
}

func TestOrderedResultsForKeepsTheResultsWithoutAnOrder(t *testing.T) {
	for answer, refusals := range map[string]int{
		"":                 0,
		`{"order":[0]}`:    1,
		`{"order":[0,0]}`:  1,
		`{"order":[0,2]}`:  1,
		`{"order":[-1,0]}`: 1,
	} {
		observer := &recordingObserver{}

		results, ordered := pluginorderings.
			New(programAnswering("order_results", answer), nil, observer).
			OrderedResultsFor(t.Context(), search, mergedResults)

		if ordered || !reflect.DeepEqual(results, mergedResults) {
			t.Errorf(
				"answer %q gave %+v, %t, want the results as they were",
				answer,
				results,
				ordered,
			)
		}
		if len(observer.refusals) != refusals {
			t.Errorf("answer %q reported %v, want %d", answer, observer.refusals, refusals)
		}
	}
}

func TestOrderedResultsForAsksNothingAboutNoResults(t *testing.T) {
	program := programAnswering("order_results", `{}`)
	if _, ordered := pluginorderings.New(program, nil, &recordingObserver{}).
		OrderedResultsFor(t.Context(), search, nil); !ordered || len(program.inputs) != 0 {
		t.Errorf("ordered %t with inputs %v, want no run", ordered, program.inputs)
	}
}

func TestAcceptPluginRefusesASourcePlugin(t *testing.T) {
	program := programAnswering("describe", `{"kind":"source","contract_version":1}`)
	err := pluginorderings.New(program, nil, &recordingObserver{}).
		AcceptPlugin(t.Context(), []string{"ct"})
	if err == nil || !strings.Contains(err.Error(), "ordering") {
		t.Errorf("AcceptPlugin = %v, want an ordering plugin asked for", err)
	}
}
