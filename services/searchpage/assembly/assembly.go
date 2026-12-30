package searchpageassembly

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/htmlresults"
	htmlresultsobserversapplog "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/htmlresultsobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/installedplugins"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/jsonresults"
	pluginprogramobserversapplog "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprogramobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprograms"
	resultlinksdirect "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultlinks/direct"
	resultlinksvisitcrawl "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultlinks/visitcrawl"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceentries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/visitrelay"
	visitrelayobserversapplog "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/visitrelayobservers/applog"
	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/httpaccesslog"
	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/httpmetrics"
	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/httpobservation"
	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/servergroup"
	"github.com/nikitakarpei/yacy-rwi-node/wallclock"
)

const (
	readHeaderLimit   = 10 * time.Second
	shutdownLimit     = 15 * time.Second
	pluginRunLimit    = 5 * time.Second
	pluginOutputBytes = 4 << 20
	msgServiceStarted = "searchpage started"
	msgServiceStopped = "searchpage stopped"
)

type Dial = func(ctx context.Context, network, address string) (net.Conn, error)

type Listeners struct {
	Page net.Listener
}

func ListenersFor(ctx context.Context, cfg ServiceConfig) (Listeners, error) {
	page, err := servergroup.Listen(ctx, cfg.ListenAddr)
	if err != nil {
		return Listeners{}, err
	}
	return Listeners{Page: page}, nil
}

func (l Listeners) Close() error {
	if err := l.Page.Close(); err != nil {
		return fmt.Errorf("close the page listener: %w", err)
	}
	return nil
}

func RunService(
	ctx context.Context,
	cfg ServiceConfig,
	listeners Listeners,
	dial Dial,
	bundledPlugins fs.FS,
	registry *prometheus.Registry,
) error {
	runtime, err := pluginprograms.New(ctx, pluginprograms.RunLimits{
		Duration:        pluginRunLimit,
		MemoryMebibytes: pluginprograms.DefaultMemoryMebibytes,
		OutputBytes:     pluginOutputBytes,
	}, cfg.PluginCacheDirectory, pluginprogramobserversapplog.PluginProgramLog{})
	if err != nil {
		return errors.Join(err, listeners.Close())
	}
	defer func() { _ = runtime.Close(context.WithoutCancel(ctx)) }()
	resultLists, err := resultListsFor(
		ctx, cfg, installedPluginsFor(cfg, runtime, bundledPlugins), dial,
	)
	if err != nil {
		return errors.Join(err, listeners.Close())
	}
	offeredSources := offeredSourcesIn(cfg.Sources)
	registry.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "searchpage_info",
		Help: "Search page application identity.",
	}, func() float64 { return 1 }))
	mux := http.NewServeMux()
	mountVisitRelay(mux, cfg.VisitCrawl, dial)
	mountSearch(mux, htmlresults.New(
		offeredSources,
		resultLists,
		resultLinksFor(cfg.VisitCrawl),
		cfg.TabBar,
		htmlresultsobserversapplog.HTMLResultsLog{},
	), jsonresults.New(offeredSources, resultLists))
	pageServer := &http.Server{
		Handler: httpobservation.NewHandler(
			mux,
			httpaccesslog.New(),
			httpmetrics.NewEndpointMetrics(registry, "searchpage"),
		),
		ReadHeaderTimeout: readHeaderLimit,
	}

	slog.InfoContext(ctx, msgServiceStarted,
		slog.String("listenAddr", listeners.Page.Addr().String()),
		slog.Any("sources", shortcutsOf(offeredSources)),
		slog.Bool("linksThroughVisitCrawl", cfg.VisitCrawl != nil),
	)

	err = servergroup.Run(ctx, shutdownLimit, []servergroup.NamedServer{
		{Name: "page", Listener: listeners.Page, Server: pageServer},
	})
	slog.InfoContext(ctx, msgServiceStopped)
	return err
}

func installedPluginsFor(
	cfg ServiceConfig,
	runtime *pluginprograms.PluginRuntime,
	bundledPlugins fs.FS,
) *installedplugins.InstalledPlugins {
	if cfg.PluginDirectory == "" {
		return installedplugins.In(runtime, bundledPlugins)
	}
	return installedplugins.In(runtime, os.DirFS(cfg.PluginDirectory), bundledPlugins)
}

func offeredSourcesIn(entries []sourceentries.SourceEntry) []searchqueries.OfferedSource {
	sources := make([]searchqueries.OfferedSource, 0, len(entries))
	for _, entry := range entries {
		if !entry.Disabled {
			sources = append(sources, searchqueries.OfferedSource{
				Shortcut: entry.Shortcut, Name: entry.Name, Explicit: entry.Explicit,
			})
		}
	}
	return sources
}

func shortcutsOf(offeredSources []searchqueries.OfferedSource) []string {
	shortcuts := make([]string, 0, len(offeredSources))
	for _, source := range offeredSources {
		shortcuts = append(shortcuts, source.Shortcut)
	}
	return shortcuts
}

func mountVisitRelay(mux *http.ServeMux, visitCrawl *VisitCrawlConfig, dial Dial) {
	if visitCrawl == nil {
		return
	}
	mux.Handle("GET "+resultlinksvisitcrawl.Path, visitrelay.New(
		visitCrawl.URL,
		dial,
		visitrelayobserversapplog.VisitRelayLog{},
	))
}

func resultLinksFor(visitCrawl *VisitCrawlConfig) htmlresults.ResultLinks {
	if visitCrawl == nil {
		return resultlinksdirect.New()
	}
	return resultlinksvisitcrawl.New(
		visitCrawl.LinkSecret,
		visitCrawl.LinkLifetime,
		wallclock.Clock{},
	)
}
