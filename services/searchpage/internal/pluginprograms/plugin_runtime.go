// Package pluginprograms compiles the WebAssembly programs of plugins and runs their commands. A
// command reads one JSON document and writes one. Each run is a new instance of the program,
// without files, network or environment, within the limits of memory, time and output. A run that
// fails is reported to the observer and gives no output.
package pluginprograms

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/experimental"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

const memoryPagesPerMebibyte = 16

type Observer interface {
	RunFailed(ctx context.Context, program string, command string, err error)
	DiagnosticsWritten(ctx context.Context, program string, command string, diagnostics string)
	UnknownFieldGiven(ctx context.Context, program string, command string, err error)
}

type RunLimits struct {
	Duration        time.Duration
	MemoryMebibytes uint32
	OutputBytes     int
}

type PluginRuntime struct {
	wasm      wazero.Runtime
	observer  Observer
	runLimits RunLimits
}

func New(ctx context.Context, runLimits RunLimits, observer Observer) (*PluginRuntime, error) {
	wasm := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().
		WithMemoryLimitPages(runLimits.MemoryMebibytes*memoryPagesPerMebibyte).
		WithCloseOnContextDone(true))
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, wasm); err != nil {
		return nil, fmt.Errorf("start WASI: %w", err)
	}
	return &PluginRuntime{wasm: wasm, observer: observer, runLimits: runLimits}, nil
}

func (r *PluginRuntime) ProgramFrom(
	ctx context.Context,
	name string,
	module []byte,
) (*Program, error) {
	compiledModule, err := r.wasm.CompileModule(
		experimental.WithCompilationWorkers(ctx, runtime.GOMAXPROCS(0)), module,
	)
	if err != nil {
		return nil, fmt.Errorf("compile plugin %s: %w", name, err)
	}
	return &Program{
		wasm:      r.wasm,
		module:    compiledModule,
		observer:  r.observer,
		name:      name,
		runLimits: r.runLimits,
	}, nil
}

func (r *PluginRuntime) Close(ctx context.Context) error {
	if err := r.wasm.Close(ctx); err != nil {
		return fmt.Errorf("close the plugin runtime: %w", err)
	}
	return nil
}
