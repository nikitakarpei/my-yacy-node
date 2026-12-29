package searchpageassembly_test

import (
	"strings"
	"testing"
	"time"

	searchpage "github.com/nikitakarpei/yacy-rwi-node/searchpage/assembly"
)

const bothSources = `[{"shortcut":"ct","name":"your crawled pages","plugin":"corpustext",` +
	`"url":"http://corpustext:8096"},{"shortcut":"ya","name":"the YaCy network",` +
	`"plugin":"yacysearch","url":"http://yacydhtsearch:8080"}]`

func everySetting() map[string]string {
	return map[string]string{
		searchpage.EnvSources:         bothSources,
		searchpage.EnvVisitCrawlURL:   "http://visitcrawl:8091",
		searchpage.EnvVisitLinkSecret: "secret",
	}
}

func getenvFrom(settings map[string]string) func(string) string {
	return func(key string) string { return settings[key] }
}

func TestLoadServiceConfigReadsTheSourcesVisitCrawlAndTheDefaults(t *testing.T) {
	cfg, err := searchpage.LoadServiceConfig(getenvFrom(everySetting()))
	if err != nil {
		t.Fatalf("LoadServiceConfig: %v", err)
	}

	if len(cfg.Sources) != 2 || cfg.Sources[0].Shortcut != "ct" ||
		cfg.Sources[1].Shortcut != "ya" {
		t.Errorf("config = %+v, want both sources", cfg)
	}
	if cfg.VisitCrawl == nil || cfg.VisitCrawl.URL.String() != "http://visitcrawl:8091" ||
		cfg.VisitCrawl.LinkSecret != "secret" ||
		cfg.VisitCrawl.LinkLifetime != searchpage.DefaultVisitLinkLifetime {
		t.Errorf(
			"visitcrawl config = %+v, want visitcrawl with the default lifetime",
			cfg.VisitCrawl,
		)
	}
	if cfg.ListenAddr != searchpage.DefaultListenAddr ||
		cfg.OpsAddr != searchpage.DefaultOpsAddr || cfg.PluginDirectory != "" ||
		cfg.Ordering.Plugin != searchpage.DefaultOrderingPlugin ||
		cfg.ResultListLifetime != searchpage.DefaultResultListLifetime {
		t.Errorf("config = %+v, want the defaults", cfg)
	}
}

func TestLoadServiceConfigReadsTheVisitLinkLifetime(t *testing.T) {
	settings := everySetting()
	settings[searchpage.EnvVisitLinkLifetime] = "1h"

	cfg, err := searchpage.LoadServiceConfig(getenvFrom(settings))
	if err != nil {
		t.Fatalf("LoadServiceConfig: %v", err)
	}

	if cfg.VisitCrawl.LinkLifetime != time.Hour {
		t.Errorf("config = %+v, want the lifetime the operator sets", cfg.VisitCrawl)
	}
}

func TestLoadServiceConfigLetsAnOperatorDisableABuiltInSource(t *testing.T) {
	cfg, err := searchpage.LoadServiceConfig(getenvFrom(map[string]string{
		searchpage.EnvBuiltInSources:       bothSources,
		searchpage.EnvSources:              `[{"shortcut":"ya","disabled":true}]`,
		searchpage.EnvPluginDirectory:      "/plugins",
		searchpage.EnvPluginCacheDirectory: "/cache",
	}))
	if err != nil {
		t.Fatalf("LoadServiceConfig: %v", err)
	}

	if len(cfg.Sources) != 2 || cfg.Sources[0].Disabled || !cfg.Sources[1].Disabled ||
		cfg.PluginDirectory != "/plugins" ||
		cfg.PluginCacheDirectory != "/cache" || cfg.VisitCrawl != nil {
		t.Errorf("config = %+v, want only the YaCy network disabled", cfg)
	}
}

func TestLoadServiceConfigReadsTheOrdering(t *testing.T) {
	settings := everySetting()
	settings[searchpage.EnvOrdering] = `{"settings":{"weights":{"ct":2}}}`

	cfg, err := searchpage.LoadServiceConfig(getenvFrom(settings))

	if err != nil || cfg.Ordering.Plugin != searchpage.DefaultOrderingPlugin ||
		string(cfg.Ordering.Settings) != `{"weights":{"ct":2}}` {
		t.Errorf("ordering = %+v, %v, want the weights of the default plugin", cfg.Ordering, err)
	}
}

func TestLoadServiceConfigRefusesTextAfterTheOrdering(t *testing.T) {
	settings := everySetting()
	settings[searchpage.EnvOrdering] = `{} {}`

	_, err := searchpage.LoadServiceConfig(getenvFrom(settings))

	if err == nil || !strings.Contains(err.Error(), searchpage.EnvOrdering) {
		t.Errorf("LoadServiceConfig = %v, want %s named", err, searchpage.EnvOrdering)
	}
}

func TestLoadServiceConfigReadsTheTabBar(t *testing.T) {
	settings := everySetting()
	settings[searchpage.EnvTabBar] = `{"tabs": [{"title": "Search", "url": "http://search:8097", "current": true}]}`

	cfg, err := searchpage.LoadServiceConfig(getenvFrom(settings))
	if err != nil {
		t.Fatalf("LoadServiceConfig: %v", err)
	}

	if len(cfg.TabBar.Tabs) != 1 || cfg.TabBar.Tabs[0].URL != "http://search:8097" {
		t.Errorf("tab bar = %+v, want the search tab", cfg.TabBar)
	}
}

func TestLoadServiceConfigRefusesATabBarItCannotShow(t *testing.T) {
	settings := everySetting()
	settings[searchpage.EnvTabBar] = `{"tabs": [{"title": "Search", "url": "http://search:8097"}]}`

	_, err := searchpage.LoadServiceConfig(getenvFrom(settings))
	if err == nil || !strings.Contains(err.Error(), searchpage.EnvTabBar) {
		t.Errorf("LoadServiceConfig = %v, want %s named", err, searchpage.EnvTabBar)
	}
}

func TestLoadServiceConfigRefusesSourcesThatItCannotSearch(t *testing.T) {
	for name, sources := range map[string]string{
		"none":         "",
		"broken":       "{",
		"all disabled": strings.ReplaceAll(bothSources, `"shortcut"`, `"disabled":true,"shortcut"`),
	} {
		t.Run(name, func(t *testing.T) {
			settings := everySetting()
			settings[searchpage.EnvSources] = sources

			_, err := searchpage.LoadServiceConfig(getenvFrom(settings))
			if err == nil || !strings.Contains(err.Error(), searchpage.EnvSources) {
				t.Errorf("LoadServiceConfig = %v, want %s named", err, searchpage.EnvSources)
			}
		})
	}
}

func TestLoadServiceConfigRefusesHalfOfVisitCrawl(t *testing.T) {
	for _, name := range []string{searchpage.EnvVisitCrawlURL, searchpage.EnvVisitLinkSecret} {
		t.Run(name, func(t *testing.T) {
			settings := everySetting()
			delete(settings, name)

			_, err := searchpage.LoadServiceConfig(getenvFrom(settings))
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("LoadServiceConfig = %v, want %s named", err, name)
			}
		})
	}
}

func TestLoadServiceConfigRefusesASettingThatItCannotUse(t *testing.T) {
	for name, value := range map[string]string{
		searchpage.EnvOrdering:           `{"weights":{}}`,
		searchpage.EnvVisitCrawlURL:      "ftp://elsewhere",
		searchpage.EnvVisitLinkLifetime:  "0s",
		searchpage.EnvResultListLifetime: "0s",
	} {
		t.Run(name, func(t *testing.T) {
			settings := everySetting()
			settings[name] = value

			_, err := searchpage.LoadServiceConfig(getenvFrom(settings))
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("LoadServiceConfig = %v, want %s named", err, name)
			}
		})
	}
}
