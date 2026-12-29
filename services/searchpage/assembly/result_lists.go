package searchpageassembly

import (
	"context"
	"fmt"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/heldresultlists"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/installedplugins"
	pluginorderingobserversapplog "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginorderingobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginorderings"
	pluginsourceobserversapplog "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginsourceobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginsources"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultlists"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	sourceendpointobserversapplog "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpointobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpoints"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceentries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcepauses"
	"github.com/nikitakarpei/yacy-rwi-node/wallclock"
)

const heldResultListLimit = 200

func resultListsFor(
	ctx context.Context,
	cfg ServiceConfig,
	plugins *installedplugins.InstalledPlugins,
	dial Dial,
) (*heldresultlists.HeldResultLists, error) {
	sources, err := searchedSourcesFor(ctx, cfg.Sources, plugins, dial)
	if err != nil {
		return nil, err
	}
	ordering, err := pluginOrderingFor(ctx, cfg, plugins)
	if err != nil {
		return nil, fmt.Errorf("ordering: %w", err)
	}
	return heldresultlists.New(
		resultlists.New(sources, ordering),
		cfg.ResultListLifetime,
		heldResultListLimit,
		wallclock.Clock{},
	), nil
}

func searchedSourcesFor(
	ctx context.Context,
	entries []sourceentries.SourceEntry,
	plugins *installedplugins.InstalledPlugins,
	dial Dial,
) ([]resultlists.SearchedSource, error) {
	sources := make([]resultlists.SearchedSource, 0, len(entries))
	for _, entry := range entries {
		if entry.Disabled {
			continue
		}
		source, err := pluginSourceFor(ctx, entry, plugins, dial)
		if err != nil {
			return nil, fmt.Errorf("source %q: %w", entry.Shortcut, err)
		}
		sources = append(sources, resultlists.SearchedSource{
			ResultSource: source,
			Source:       searchqueries.Source(entry.Shortcut),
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
		sourcepauses.New(wallclock.Clock{}),
		pluginsourceobserversapplog.For(entry.Shortcut),
	)
	return source, source.AcceptPlugin(ctx)
}

func pluginOrderingFor(
	ctx context.Context,
	cfg ServiceConfig,
	plugins *installedplugins.InstalledPlugins,
) (*pluginorderings.PluginOrdering, error) {
	program, err := plugins.ProgramOf(ctx, cfg.Ordering.Plugin)
	if err != nil {
		return nil, err
	}
	ordering := pluginorderings.New(
		program, cfg.Ordering.Settings, pluginorderingobserversapplog.PluginOrderingLog{},
	)
	shortcuts := make([]string, 0, len(cfg.Sources))
	for _, entry := range cfg.Sources {
		shortcuts = append(shortcuts, entry.Shortcut)
	}
	return ordering, ordering.AcceptPlugin(ctx, shortcuts)
}
