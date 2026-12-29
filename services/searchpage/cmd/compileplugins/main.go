// Command compileplugins fills a plugin cache directory with the compiled plugins that searchpage
// ships, so that the next start with this cache does not compile them.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/installedplugins"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprogramobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprograms"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/shippedplugins"
)

func main() {
	if err := compileInto(context.Background(), os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func compileInto(ctx context.Context, cacheDirectory string) error {
	runtime, err := pluginprograms.New(
		ctx,
		pluginprograms.RunLimits{MemoryMebibytes: 64},
		cacheDirectory,
		applog.PluginProgramLog{},
	)
	if err != nil {
		return err
	}
	defer func() { _ = runtime.Close(ctx) }()
	plugins := installedplugins.In("", runtime)
	for _, name := range shippedplugins.Names() {
		if _, err := plugins.ProgramOf(ctx, name); err != nil {
			return err
		}
	}
	return nil
}
