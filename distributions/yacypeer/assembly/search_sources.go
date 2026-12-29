package yacypeerassembly

import "encoding/json"

type searchSource struct {
	Shortcut string `json:"shortcut"`
	Name     string `json:"name"`
	Plugin   string `json:"plugin"`
	Address  string `json:"address"`
}

func searchSourcesSettingFor(upstreamURLs serviceURLs) string {
	setting, _ := json.Marshal([]searchSource{
		{
			Shortcut: "ct",
			Name:     "your crawled pages",
			Plugin:   "corpustext",
			Address:  upstreamURLs[corpustextService].String(),
		},
		{
			Shortcut: "ya",
			Name:     "the YaCy network",
			Plugin:   "yacysearch",
			Address:  upstreamURLs[yacydhtsearchService].String(),
		},
	})
	return string(setting)
}
