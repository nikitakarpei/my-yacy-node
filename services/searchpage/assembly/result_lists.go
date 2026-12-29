package searchpageassembly

import (
	"context"
	"fmt"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/heldresultlists"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/installedplugins"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginacceptance"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprograms"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultlists"
	resultorderingobserversapplog "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultorderingobservers/applog"
	resultorderingsplugin "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultorderings/plugin"
	resultsourceobserversapplog "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultsourceobservers/applog"
	resultsourcesplugin "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultsources/plugin"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	sourceendpointobserversapplog "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpointobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpoints"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceentries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcepauses"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/orderingcontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
	"github.com/nikitakarpei/yacy-rwi-node/wallclock"
)

const heldResultListLimit = 200

func resultListsFor(
	ctx context.Context,
	cfg ServiceConfig,
	plugins *installedplugins.InstalledPlugins,
	dial Dial,
) (*heldresultlists.HeldResultLists, error) {
	sources, err := offeredSourcesFor(ctx, cfg.Sources, plugins, dial)
	if err != nil {
		return nil, err
	}
	ordering, err := resultOrderingFor(ctx, cfg, plugins)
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

func offeredSourcesFor(
	ctx context.Context,
	entries []sourceentries.SourceEntry,
	plugins *installedplugins.InstalledPlugins,
	dial Dial,
) ([]resultlists.OfferedSource, error) {
	sources := make([]resultlists.OfferedSource, 0, len(entries))
	for _, entry := range entries {
		if entry.Disabled {
			continue
		}
		source, err := resultSourceFor(ctx, entry, plugins, dial)
		if err != nil {
			return nil, fmt.Errorf("source %q: %w", entry.Shortcut, err)
		}
		sources = append(sources, resultlists.OfferedSource{
			ResultSource: source,
			Shortcut:     searchqueries.Shortcut(entry.Shortcut),
		})
	}
	return sources, nil
}

func resultSourceFor(
	ctx context.Context,
	entry sourceentries.SourceEntry,
	plugins *installedplugins.InstalledPlugins,
	dial Dial,
) (*resultsourcesplugin.ResultSource, error) {
	program, err := acceptedProgramOf(
		ctx,
		entry.Plugin,
		pluginacceptance.Contract{
			Kind:     sourcecontract.Kind,
			Versions: []int{sourcecontract.Version},
		},
		sourcecontract.Configuration{
			URL:             entry.URL.String(),
			Settings:        entry.Settings,
			CredentialNames: entry.Credentials.Names(),
		},
		plugins,
	)
	if err != nil {
		return nil, err
	}
	return resultsourcesplugin.New(
		program,
		sourceendpoints.New(
			entry.URL,
			entry.Credentials,
			dial,
			sourceendpointobserversapplog.For(entry.Shortcut),
		),
		resultsourcesplugin.Configuration{
			URL:         entry.URL.String(),
			Settings:    entry.Settings,
			ResultLimit: entry.ResultLimit,
			Deadline:    entry.Deadline,
		},
		sourcepauses.New(wallclock.Clock{}),
		resultsourceobserversapplog.For(entry.Shortcut),
	), nil
}

func acceptedProgramOf(
	ctx context.Context,
	plugin string,
	contract pluginacceptance.Contract,
	configuration any,
	plugins *installedplugins.InstalledPlugins,
) (*pluginprograms.Program, error) {
	program, err := plugins.ProgramOf(ctx, plugin)
	if err != nil {
		return nil, err
	}
	return program, pluginacceptance.RefusalOf(ctx, program, contract, configuration)
}

func resultOrderingFor(
	ctx context.Context,
	cfg ServiceConfig,
	plugins *installedplugins.InstalledPlugins,
) (*resultorderingsplugin.ResultOrdering, error) {
	shortcuts := make([]string, 0, len(cfg.Sources))
	for _, entry := range cfg.Sources {
		shortcuts = append(shortcuts, entry.Shortcut)
	}
	program, err := acceptedProgramOf(
		ctx,
		cfg.Ordering.Plugin,
		pluginacceptance.Contract{
			Kind:     orderingcontract.Kind,
			Versions: []int{orderingcontract.Version},
		},
		orderingcontract.Configuration{Settings: cfg.Ordering.Settings, Sources: shortcuts},
		plugins,
	)
	if err != nil {
		return nil, err
	}
	return resultorderingsplugin.New(
		program, cfg.Ordering.Settings, resultorderingobserversapplog.ResultOrderingLog{},
	), nil
}
