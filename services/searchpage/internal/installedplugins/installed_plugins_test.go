package installedplugins_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/installedplugins"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprogramobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprograms"
)

var emptyModule = []byte("\x00asm\x01\x00\x00\x00")

func TestProgramOfFindsAPluginInTheDirectoryAndCompilesItOnce(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(directory, "own.wasm"), emptyModule, 0o600,
	); err != nil {
		t.Fatalf("write the plugin: %v", err)
	}
	plugins := installedplugins.In(directory, runtimeFor(t))

	first, err := plugins.ProgramOf(t.Context(), "own.wasm")
	if err != nil {
		t.Fatalf("ProgramOf: %v", err)
	}
	second, err := plugins.ProgramOf(t.Context(), "own.wasm")

	if err != nil || first != second || first.Name() != "own.wasm" {
		t.Errorf("ProgramOf gave %p, then %p, %v, want one program", first, second, err)
	}
}

func TestProgramOfRefusesAPluginThatIsNotInstalled(t *testing.T) {
	directory := t.TempDir()
	broken := filepath.Join(directory, "broken.wasm")
	if err := os.WriteFile(broken, []byte("text"), 0o600); err != nil {
		t.Fatalf("write the plugin: %v", err)
	}
	for name, plugin := range map[string]struct{ directory, name string }{
		"not shipped":         {directory, "unknown"},
		"not in directory":    {directory, "missing.wasm"},
		"outside directory":   {filepath.Join(directory, ".."), broken},
		"not WebAssembly":     {directory, "broken.wasm"},
		"no directory":        {"", "own.wasm"},
		"directory not found": {filepath.Join(directory, "none"), "own.wasm"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := installedplugins.In(plugin.directory, runtimeFor(t)).
				ProgramOf(t.Context(), plugin.name); err == nil {
				t.Error("ProgramOf = nil, want a refusal")
			}
		})
	}
}

func runtimeFor(t *testing.T) *pluginprograms.PluginRuntime {
	t.Helper()
	runtime, err := pluginprograms.New(t.Context(), pluginprograms.RunLimits{
		Duration: time.Second, MemoryMebibytes: 1, OutputBytes: 1,
	}, "", applog.PluginProgramLog{})
	if err != nil {
		t.Fatalf("start the plugin runtime: %v", err)
	}
	t.Cleanup(func() { _ = runtime.Close(t.Context()) })
	return runtime
}
