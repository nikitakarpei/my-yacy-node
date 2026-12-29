package yacypeerassembly

import "encoding/json"

const mwmblURL = "https://mwmbl.org"

type searchSource struct {
	Shortcut string `json:"shortcut"`
	Name     string `json:"name"`
	Plugin   string `json:"plugin"`
	URL      string `json:"url"`
	Explicit bool   `json:"explicit"`
}

func searchSourcesSettingFor(upstreamURLs serviceURLs) string {
	setting, _ := json.Marshal([]searchSource{
		{
			Shortcut: "ct",
			Name:     "your crawled pages",
			Plugin:   "corpustext",
			URL:      upstreamURLs[corpustextService].String(),
		},
		{
			Shortcut: "ya",
			Name:     "the YaCy network",
			Plugin:   "yacysearch",
			URL:      upstreamURLs[yacydhtsearchService].String(),
		},
		{
			Shortcut: "mw",
			Name:     "Mwmbl",
			Plugin:   "mwmbl",
			URL:      mwmblURL,
			Explicit: true,
		},
	})
	return string(setting)
}
