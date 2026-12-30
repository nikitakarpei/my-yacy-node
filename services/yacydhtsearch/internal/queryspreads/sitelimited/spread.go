// Package sitelimited keeps only the documents of the site a query names, both in
// what another spread finds and in the findings it hands to the growth on the way.
package sitelimited

import (
	"context"

	"github.com/nikitakarpei/yacy-rwi-node/pagesite"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/peerchoice"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/queryfindings"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/searchquery"
)

type QuerySpread interface {
	SpreadOverPeers(
		ctx context.Context,
		query searchquery.Query,
		chosenPeersPerQueryWord peerchoice.ChosenPeersPerQueryWord,
		growth queryfindings.Growth,
	) queryfindings.Findings
}

type Spread struct {
	querySpread QuerySpread
}

func New(querySpread QuerySpread) Spread {
	return Spread{querySpread: querySpread}
}

func (s Spread) SpreadOverPeers(
	ctx context.Context,
	query searchquery.Query,
	chosenPeersPerQueryWord peerchoice.ChosenPeersPerQueryWord,
	growth queryfindings.Growth,
) queryfindings.Findings {
	return s.querySpread.SpreadOverPeers(
		ctx, query, chosenPeersPerQueryWord, growthOfOneSite{growth: growth, site: query.Site},
	).WithOnlyDocumentsOf(query.Site)
}

type growthOfOneSite struct {
	growth queryfindings.Growth
	site   pagesite.Site
}

func (g growthOfOneSite) FindingsGrew(findings queryfindings.Findings) {
	g.growth.FindingsGrew(findings.WithOnlyDocumentsOf(g.site))
}
