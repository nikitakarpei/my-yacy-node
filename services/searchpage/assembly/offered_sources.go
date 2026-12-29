package searchpageassembly

import (
	"context"
	"fmt"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/installedplugins"
	pluginsourceobserversapplog "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginsourceobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginsources"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchpages"
	sourceendpointobserversapplog "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpointobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpoints"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceentries"
	"github.com/nikitakarpei/yacy-rwi-node/wallclock"
)

func offeredSourcesFor(
	ctx context.Context,
	entries []sourceentries.SourceEntry,
	plugins *installedplugins.InstalledPlugins,
	dial Dial,
) ([]searchpages.OfferedSource, error) {
	sources := make([]searchpages.OfferedSource, 0, len(entries))
	for _, entry := range entries {
		if entry.Disabled {
			continue
		}
		source, err := pluginSourceFor(ctx, entry, plugins, dial)
		if err != nil {
			return nil, fmt.Errorf("source %q: %w", entry.Shortcut, err)
		}
		sources = append(sources, searchpages.OfferedSource{
			ResultSource: source,
			Shortcut:     entry.Shortcut,
			Name:         entry.Name,
			Explicit:     entry.Explicit,
		})
	}
	return sources, nil
}

func pluginSourceFor(
	ctx context.Context,
	entry sourceentries.SourceEntry,
	plugins *installedplugins.InstalledPlugins,
	dial Dial,
) (*pluginsources.PluginSource, error) {
	program, err := plugins.ProgramOf(ctx, entry.Plugin)
	if err != nil {
		return nil, err
	}
	source := pluginsources.New(
		program,
		sourceendpoints.New(
			entry.Address,
			entry.Credentials,
			dial,
			sourceendpointobserversapplog.For(entry.Shortcut),
		),
		pluginsources.Configuration{
			Address:         entry.Address.String(),
			Settings:        entry.Settings,
			CredentialNames: entry.Credentials.Names(),
			Depth:           entry.Depth,
			Deadline:        entry.Deadline,
		},
		wallclock.Clock{},
		pluginsourceobserversapplog.For(entry.Shortcut),
	)
	return source, source.AcceptPlugin(ctx)
}
