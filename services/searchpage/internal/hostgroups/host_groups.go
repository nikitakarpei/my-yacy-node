// Package hostgroups puts the results of one host together. A group takes the place of the best
// result of its host and shows only the first results, so that one host does not fill a page.
package hostgroups

import (
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pagesite"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

const resultsShownPerHost = 4

type HostGroup struct {
	Host           string
	Results        []searchresults.MergedResult
	HasMoreResults bool
}

func GroupsPerHostFrom(results []searchresults.MergedResult) []HostGroup {
	var groups []HostGroup
	indexesByHost := map[string]int{}
	for _, result := range results {
		host := pagesite.HostOf(result.URL)
		index, grouped := indexesByHost[host]
		if !grouped {
			indexesByHost[host] = len(groups)
			groups = append(groups, groupFrom(result))
			continue
		}
		groups[index].add(result)
	}
	return groups
}

func groupFrom(result searchresults.MergedResult) HostGroup {
	return HostGroup{
		Host:    pagesite.HostOf(result.URL),
		Results: []searchresults.MergedResult{result},
	}
}

func (g *HostGroup) add(result searchresults.MergedResult) {
	if len(g.Results) == resultsShownPerHost {
		g.HasMoreResults = true
		return
	}
	g.Results = append(g.Results, result)
}

func GroupsPerResultFrom(results []searchresults.MergedResult) []HostGroup {
	groups := make([]HostGroup, 0, len(results))
	for _, result := range results {
		groups = append(groups, groupFrom(result))
	}
	return groups
}
