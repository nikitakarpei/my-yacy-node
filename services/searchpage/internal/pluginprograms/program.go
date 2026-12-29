package pluginprograms

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/tetratelabs/wazero"
)

var errOutputTooLarge = errors.New("the output is too large")

type Program struct {
	wasm      wazero.Runtime
	module    wazero.CompiledModule
	observer  Observer
	name      string
	runLimits RunLimits
}

func (p *Program) Name() string {
	return p.name
}

func (p *Program) Run(ctx context.Context, command string, input any, output any) bool {
	document, err := p.documentFrom(ctx, command, input)
	if err == nil {
		err = p.decode(ctx, command, document, output)
	}
	if err != nil {
		p.observer.RunFailed(ctx, p.name, command, err)
		return false
	}
	return true
}

func (p *Program) documentFrom(ctx context.Context, command string, input any) ([]byte, error) {
	inputDocument, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("write the input: %w", err)
	}
	runCtx, cancel := context.WithTimeout(ctx, p.runLimits.Duration)
	defer cancel()
	output := limitedOutput{byteLimit: p.runLimits.OutputBytes}
	diagnostics := limitedOutput{byteLimit: p.runLimits.OutputBytes}
	instance, err := p.wasm.InstantiateModule(runCtx, p.module, wazero.NewModuleConfig().
		WithName("").
		WithArgs(p.name, command).
		WithStdin(bytes.NewReader(inputDocument)).
		WithStdout(&output).
		WithStderr(&diagnostics).
		WithRandSource(rand.Reader).
		WithSysWalltime().
		WithSysNanotime().
		WithSysNanosleep())
	if instance != nil {
		defer func() { _ = instance.Close(ctx) }()
	}
	if diagnostics.content.Len() > 0 {
		p.observer.DiagnosticsWritten(ctx, p.name, command, diagnostics.content.String())
	}
	if err != nil {
		return nil, fmt.Errorf("run: %w", err)
	}
	return output.content.Bytes(), nil
}

func (p *Program) decode(
	ctx context.Context,
	command string,
	document []byte,
	output any,
) error {
	if err := json.Unmarshal(document, output); err != nil {
		return fmt.Errorf("read the output: %w", err)
	}
	knownFieldsOnly := json.NewDecoder(bytes.NewReader(document))
	knownFieldsOnly.DisallowUnknownFields()
	if err := knownFieldsOnly.Decode(output); err != nil {
		p.observer.UnknownFieldGiven(ctx, p.name, command, err)
	}
	return nil
}

type limitedOutput struct {
	content   bytes.Buffer
	byteLimit int
}

func (o *limitedOutput) Write(data []byte) (int, error) {
	if o.content.Len()+len(data) > o.byteLimit {
		return 0, errOutputTooLarge
	}
	o.content.Write(data)
	return len(data), nil
}
