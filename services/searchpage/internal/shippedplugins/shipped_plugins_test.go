package shippedplugins_test

import (
	"bytes"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/shippedplugins"
)

func TestModuleOfGivesTheWebAssemblyOfEachShippedPlugin(t *testing.T) {
	for _, name := range []string{"brave", "corpustext", "yacysearch", "reciprocalrank"} {
		module, err := shippedplugins.ModuleOf(name)
		if err != nil || !bytes.HasPrefix(module, []byte("\x00asm")) {
			t.Errorf("ModuleOf(%s) = %d bytes, %v, want a WebAssembly module",
				name, len(module), err)
		}
	}
}

func TestModuleOfRefusesAPluginThatIsNotShipped(t *testing.T) {
	for _, name := range []string{"unknown", "../shipped_plugins", ""} {
		if _, err := shippedplugins.ModuleOf(name); err == nil {
			t.Errorf("ModuleOf(%q) = nil, want a refusal", name)
		}
	}
}

func TestNamesAreThePluginsThatModuleOfGives(t *testing.T) {
	names := shippedplugins.Names()
	if len(names) == 0 {
		t.Fatal("no plugin is shipped")
	}
	for _, name := range names {
		if _, err := shippedplugins.ModuleOf(name); err != nil {
			t.Errorf("ModuleOf(%s): %v", name, err)
		}
	}
}
