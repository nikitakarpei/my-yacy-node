// Package installedplugins finds the plugins that an operator names. The plugin with the name brave is
// the file brave.wasm in the first directory that has it. Each plugin is compiled once, however many
// sources use it.
package installedplugins

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprograms"
)

const moduleExtension = ".wasm"

var errNotInstalled = errors.New("no plugin directory has the file")

type InstalledPlugins struct {
	runtime     *pluginprograms.PluginRuntime
	programs    map[string]*pluginprograms.Program
	directories []fs.FS
}

func In(runtime *pluginprograms.PluginRuntime, directories ...fs.FS) *InstalledPlugins {
	return &InstalledPlugins{
		runtime:     runtime,
		programs:    map[string]*pluginprograms.Program{},
		directories: directories,
	}
}

func (p *InstalledPlugins) ProgramOf(
	ctx context.Context,
	plugin string,
) (*pluginprograms.Program, error) {
	if program, compiled := p.programs[plugin]; compiled {
		return program, nil
	}
	module, err := p.moduleOf(plugin)
	if err != nil {
		return nil, fmt.Errorf("plugin %q: %w", plugin, err)
	}
	program, err := p.runtime.ProgramFrom(ctx, plugin, module)
	if err != nil {
		return nil, err
	}
	p.programs[plugin] = program
	return program, nil
}

func (p *InstalledPlugins) moduleOf(plugin string) ([]byte, error) {
	file := plugin + moduleExtension
	for _, directory := range p.directories {
		module, err := fs.ReadFile(directory, file)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read the module: %w", err)
		}
		return module, nil
	}
	return nil, fmt.Errorf("%w %s", errNotInstalled, file)
}
