package searchpageassembly

import (
	"net/url"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceentries"
	"github.com/nikitakarpei/yacy-rwi-node/webuistyle"
)

type ServiceConfig struct {
	Sources              []sourceentries.SourceEntry
	VisitCrawl           *VisitCrawlConfig
	TabBar               webuistyle.TabBar
	ListenAddr           string
	OpsAddr              string
	PluginDirectory      string
	PluginCacheDirectory string
}

type VisitCrawlConfig struct {
	URL          *url.URL
	LinkSecret   string
	LinkLifetime time.Duration
}
