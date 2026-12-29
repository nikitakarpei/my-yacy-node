package pluginacceptance_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginacceptance"
)

type scriptedProgram map[string]string

func (p scriptedProgram) Run(_ context.Context, command string, _ any, output any) bool {
	return json.Unmarshal([]byte(p[command]), output) == nil
}

var contract = pluginacceptance.Contract{Kind: "source", Versions: []int{1, 2}}

func TestRefusalOfIsNoneForEachKnownVersionOfTheContract(t *testing.T) {
	for _, version := range []string{"1", "2"} {
		program := scriptedProgram{
			"describe":            `{"kind":"source","contract_version":` + version + `}`,
			"check_configuration": `{}`,
		}
		if err := pluginacceptance.RefusalOf(t.Context(), program, contract, nil); err != nil {
			t.Errorf("RefusalOf version %s = %v, want none", version, err)
		}
	}
}

func TestRefusalOfSaysWhyAPluginCannotBeUsed(t *testing.T) {
	known := `{"kind":"source","contract_version":1}`
	for name, refusal := range map[string]struct {
		program scriptedProgram
		text    string
	}{
		"no description": {scriptedProgram{}, "describe"},
		"other kind":     {scriptedProgram{"describe": `{"kind":"x","contract_version":1}`}, "x 1"},
		"other version":  {scriptedProgram{"describe": `{"kind":"source"}`}, "source 0"},
		"no verdict":     {scriptedProgram{"describe": known}, "check_configuration"},
		"bad configuration": {
			scriptedProgram{"describe": known, "check_configuration": `{"failure":"no key"}`},
			"no key",
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := pluginacceptance.RefusalOf(t.Context(), refusal.program, contract, nil)
			if err == nil || !strings.Contains(err.Error(), refusal.text) {
				t.Errorf("RefusalOf = %v, want a refusal with %q", err, refusal.text)
			}
		})
	}
}
