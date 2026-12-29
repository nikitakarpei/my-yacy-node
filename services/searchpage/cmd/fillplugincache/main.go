// Command fillplugincache fills a plugin cache directory with the compiled plugins of a plugin
// directory, so that the next start with this cache does not compile them:
// fillplugincache <plugin directory> <cache directory>.
package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/installedplugins"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprogramobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprograms"
)

func main() {
	if err := fillCache(context.Background(), os.DirFS(os.Args[1]), os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func fillCache(ctx context.Context, directory fs.FS, cacheDirectory string) error {
	runtime, err := pluginprograms.New(
		ctx,
		pluginprograms.RunLimits{MemoryMebibytes: pluginprograms.DefaultMemoryMebibytes},
		cacheDirectory,
		applog.PluginProgramLog{},
	)
	if err != nil {
		return err
	}
	defer func() { _ = runtime.Close(ctx) }()
	files, err := fs.Glob(directory, "*.wasm")
	if err != nil {
		return fmt.Errorf("list the plugins: %w", err)
	}
	plugins := installedplugins.In(runtime, directory)
	for _, file := range files {
		if _, err := plugins.ProgramOf(ctx, strings.TrimSuffix(file, path.Ext(file))); err != nil {
			return err
		}
	}
	return nil
}
