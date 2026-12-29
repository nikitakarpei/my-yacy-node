package plugincommands_test

import (
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/plugincommands"
)

var commands = map[string]plugincommands.Command{
	"double": plugincommands.CommandFrom(func(number int) int { return 2 * number }),
}

func TestRunAnswersTheCommandThatTheArgumentsName(t *testing.T) {
	var output strings.Builder

	err := plugincommands.Run(commands, []string{"double"}, strings.NewReader("21"), &output)

	if err != nil || strings.TrimSpace(output.String()) != "42" {
		t.Errorf("Run = %q, %v, want the doubled number", output.String(), err)
	}
}

func TestRunRefusesACommandThatThePluginDoesNotHave(t *testing.T) {
	for _, arguments := range [][]string{nil, {"triple"}} {
		if err := plugincommands.Run(
			commands, arguments, strings.NewReader("21"), &strings.Builder{},
		); err == nil {
			t.Errorf("Run(%v) = nil, want a refusal", arguments)
		}
	}
}

func TestRunRefusesAnInputThatIsNotTheDocumentOfTheCommand(t *testing.T) {
	err := plugincommands.Run(
		commands, []string{"double"}, strings.NewReader(`"text"`), &strings.Builder{},
	)
	if err == nil {
		t.Error("Run = nil, want the input refused")
	}
}
