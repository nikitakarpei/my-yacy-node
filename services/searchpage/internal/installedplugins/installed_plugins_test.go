package installedplugins_test

import (
	"testing"
	"testing/fstest"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/installedplugins"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprogramobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprograms"
)

var emptyModule = []byte("\x00asm\x01\x00\x00\x00")

func TestProgramOfFindsAPluginAndCompilesItOnce(t *testing.T) {
	plugins := installedplugins.In(
		runtimeFor(t), fstest.MapFS{}, fstest.MapFS{"own.wasm": {Data: emptyModule}},
	)

	first, err := plugins.ProgramOf(t.Context(), "own")
	if err != nil {
		t.Fatalf("ProgramOf: %v", err)
	}
	second, err := plugins.ProgramOf(t.Context(), "own")

	if err != nil || first != second || first.Name() != "own" {
		t.Errorf("ProgramOf gave %p, then %p, %v, want one program", first, second, err)
	}
}

func TestProgramOfPrefersTheFirstDirectory(t *testing.T) {
	plugins := installedplugins.In(
		runtimeFor(t),
		fstest.MapFS{"own.wasm": {Data: emptyModule}},
		fstest.MapFS{"own.wasm": {Data: []byte("text")}},
	)

	if _, err := plugins.ProgramOf(t.Context(), "own"); err != nil {
		t.Errorf("ProgramOf = %v, want the module of the first directory", err)
	}
}

func TestProgramOfRefusesAPluginThatItCannotUse(t *testing.T) {
	plugins := installedplugins.In(
		runtimeFor(t), fstest.MapFS{"broken.wasm": {Data: []byte("text")}},
	)
	for name, plugin := range map[string]string{
		"not installed":     "unknown",
		"outside directory": "../broken",
		"not WebAssembly":   "broken",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := plugins.ProgramOf(t.Context(), plugin); err == nil {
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
