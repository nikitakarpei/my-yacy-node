// Package shippedplugins carries the WebAssembly modules of the plugins that come with searchpage.
package shippedplugins

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

const (
	modulesDirectory = "modules/"
	moduleExtension  = ".wasm"
)

var errNotShipped = errors.New("searchpage does not ship this plugin")

//go:embed all:modules
var modules embed.FS

func ModuleOf(name string) ([]byte, error) {
	module, err := modules.ReadFile(modulesDirectory + name + moduleExtension)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", errNotShipped, name)
	}
	if err != nil {
		return nil, fmt.Errorf("read plugin %s: %w", name, err)
	}
	return module, nil
}

func Names() []string {
	paths, _ := fs.Glob(modules, modulesDirectory+"*"+moduleExtension)
	names := make([]string, 0, len(paths))
	for _, modulePath := range paths {
		names = append(names, strings.TrimSuffix(path.Base(modulePath), moduleExtension))
	}
	return names
}
