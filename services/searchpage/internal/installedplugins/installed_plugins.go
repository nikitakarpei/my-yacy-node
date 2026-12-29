// Package installedplugins finds the plugins that an operator names: the ones that come with
// searchpage by their bare name, and the ones in the plugin directory by their file name. It
// compiles each plugin once, however many sources use it.
package installedplugins

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprograms"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/shippedplugins"
)

const moduleExtension = ".wasm"

var errNoDirectory = errors.New("no plugin directory is set")

type InstalledPlugins struct {
	runtime   *pluginprograms.PluginRuntime
	programs  map[string]*pluginprograms.Program
	directory string
}

func In(directory string, runtime *pluginprograms.PluginRuntime) *InstalledPlugins {
	return &InstalledPlugins{
		runtime:   runtime,
		programs:  map[string]*pluginprograms.Program{},
		directory: directory,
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
		return nil, err
	}
	program, err := p.runtime.ProgramFrom(ctx, plugin, module)
	if err != nil {
		return nil, err
	}
	p.programs[plugin] = program
	return program, nil
}

func (p *InstalledPlugins) moduleOf(plugin string) ([]byte, error) {
	if !strings.HasSuffix(plugin, moduleExtension) {
		return shippedplugins.ModuleOf(plugin)
	}
	if p.directory == "" {
		return nil, fmt.Errorf("plugin %s: %w", plugin, errNoDirectory)
	}
	directory, err := os.OpenRoot(p.directory)
	if err != nil {
		return nil, fmt.Errorf("open the plugin directory: %w", err)
	}
	defer func() { _ = directory.Close() }()
	module, err := directory.ReadFile(plugin)
	if err != nil {
		return nil, fmt.Errorf("read plugin %s: %w", plugin, err)
	}
	return module, nil
}
