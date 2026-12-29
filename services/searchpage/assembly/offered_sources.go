package searchpageassembly

import (
	"context"
	"fmt"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/installedplugins"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginacceptance"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprograms"
	resultsourceobserversapplog "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultsourceobservers/applog"
	resultsourcesplugin "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultsources/plugin"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchpages"
	sourceendpointobserversapplog "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpointobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpoints"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceentries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcepauses"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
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
		source, err := resultSourceFor(ctx, entry, plugins, dial)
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
