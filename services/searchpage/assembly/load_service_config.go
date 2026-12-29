package searchpageassembly

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceentries"
	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/envconfig"
	"github.com/nikitakarpei/yacy-rwi-node/webuistyle"
)

const (
	EnvListenAddr           = "SEARCHPAGE_LISTEN_ADDR"
	EnvSources              = "SEARCHPAGE_SOURCES"
	EnvBuiltInSources       = "SEARCHPAGE_BUILT_IN_SOURCES"
	EnvPluginDirectory      = "SEARCHPAGE_PLUGIN_DIRECTORY"
	EnvPluginCacheDirectory = "SEARCHPAGE_PLUGIN_CACHE_DIRECTORY"
	EnvOrdering             = "SEARCHPAGE_ORDERING"
	EnvResultListLifetime   = "SEARCHPAGE_RESULT_LIST_LIFETIME"
	EnvVisitCrawlURL        = "SEARCHPAGE_VISITCRAWL_URL"
	EnvVisitLinkSecret      = "VISITCRAWL_LINK_SECRET"
	EnvVisitLinkLifetime    = "SEARCHPAGE_VISIT_LINK_LIFETIME"
	EnvTabBar               = "SEARCHPAGE_TAB_BAR"
	EnvOpsAddr              = "SEARCHPAGE_OPS_ADDR"
)

const (
	DefaultListenAddr         = ":8097"
	DefaultOrderingPlugin     = "reciprocalrank"
	DefaultResultListLifetime = 10 * time.Minute
	DefaultVisitLinkLifetime  = 24 * time.Hour
	DefaultOpsAddr            = ":9090"
)

var (
	errNoSource          = errors.New("set at least one source that is not disabled")
	errTextAfterOrdering = errors.New("there is text after the ordering")
	errHalfOfVisitCrawl  = errors.New("set both or neither")
)

func LoadServiceConfig(getenv func(string) string) (ServiceConfig, error) {
	sources, err := sourcesFrom(getenv)
	if err != nil {
		return ServiceConfig{}, err
	}
	ordering, err := orderingConfigFrom(getenv)
	if err != nil {
		return ServiceConfig{}, err
	}
	resultListLifetime, err := envconfig.Duration(
		getenv, EnvResultListLifetime, DefaultResultListLifetime,
	)
	if err != nil {
		return ServiceConfig{}, err
	}
	visitCrawl, err := visitCrawlConfigFrom(getenv)
	if err != nil {
		return ServiceConfig{}, err
	}
	tabBar, err := webuistyle.TabBarFrom(getenv(EnvTabBar))
	if err != nil {
		return ServiceConfig{}, fmt.Errorf("%s: %w", EnvTabBar, err)
	}

	return ServiceConfig{
		Sources:              sources,
		VisitCrawl:           visitCrawl,
		TabBar:               tabBar,
		ListenAddr:           envconfig.String(getenv, EnvListenAddr, DefaultListenAddr),
		OpsAddr:              envconfig.String(getenv, EnvOpsAddr, DefaultOpsAddr),
		PluginDirectory:      envconfig.String(getenv, EnvPluginDirectory, ""),
		PluginCacheDirectory: envconfig.String(getenv, EnvPluginCacheDirectory, ""),
		Ordering:             ordering,
		ResultListLifetime:   resultListLifetime,
	}, nil
}

func sourcesFrom(getenv func(string) string) ([]sourceentries.SourceEntry, error) {
	sources, err := sourceentries.EntriesFrom(getenv(EnvBuiltInSources), getenv(EnvSources))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", EnvSources, err)
	}
	if !slices.ContainsFunc(sources, func(source sourceentries.SourceEntry) bool {
		return !source.Disabled
	}) {
		return nil, fmt.Errorf("%s: %w", EnvSources, errNoSource)
	}
	return sources, nil
}

func orderingConfigFrom(getenv func(string) string) (OrderingConfig, error) {
	ordering := OrderingConfig{Plugin: DefaultOrderingPlugin}
	document := strings.TrimSpace(getenv(EnvOrdering))
	if document == "" {
		return ordering, nil
	}
	decoder := json.NewDecoder(strings.NewReader(document))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&ordering); err != nil {
		return OrderingConfig{}, fmt.Errorf("%s: %w", EnvOrdering, err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return OrderingConfig{}, fmt.Errorf("%s: %w", EnvOrdering, errTextAfterOrdering)
	}
	return ordering, nil
}

func optionalHTTPURL(getenv func(string) string, key string) (*url.URL, error) {
	if strings.TrimSpace(getenv(key)) == "" {
		return nil, nil
	}
	return envconfig.RequiredHTTPURL(getenv, key)
}

func visitCrawlConfigFrom(getenv func(string) string) (*VisitCrawlConfig, error) {
	visitCrawlURL, err := optionalHTTPURL(getenv, EnvVisitCrawlURL)
	if err != nil {
		return nil, err
	}
	linkSecret := strings.TrimSpace(getenv(EnvVisitLinkSecret))
	if visitCrawlURL == nil && linkSecret == "" {
		return nil, nil
	}
	if visitCrawlURL == nil || linkSecret == "" {
		return nil, fmt.Errorf(
			"%s, %s: %w", EnvVisitCrawlURL, EnvVisitLinkSecret, errHalfOfVisitCrawl,
		)
	}
	linkLifetime, err := envconfig.Duration(getenv, EnvVisitLinkLifetime, DefaultVisitLinkLifetime)
	if err != nil {
		return nil, err
	}
	return &VisitCrawlConfig{
		URL:          visitCrawlURL,
		LinkSecret:   linkSecret,
		LinkLifetime: linkLifetime,
	}, nil
}
