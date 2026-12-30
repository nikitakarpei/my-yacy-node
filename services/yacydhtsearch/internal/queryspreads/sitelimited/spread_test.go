package sitelimited_test

import (
	"context"
	"slices"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/peerchoice"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/queryfindings"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/queryreading"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/queryspreads/sitelimited"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/searchquery"
	"github.com/nikitakarpei/yacy-rwi-node/yacymodel"
)

var findingsOfThreeSites = queryfindings.Findings{FoundDocuments: []queryfindings.FoundDocument{
	{Address: "https://example.com/"},
	{Address: "https://other.example/"},
	{Address: "http://docs.example.com/"},
}}

type spreadThatGrowsOnce struct{}

func (spreadThatGrowsOnce) SpreadOverPeers(
	_ context.Context,
	_ searchquery.Query,
	_ peerchoice.ChosenPeersPerQueryWord,
	growth queryfindings.Growth,
) queryfindings.Findings {
	growth.FindingsGrew(findingsOfThreeSites)

	return findingsOfThreeSites
}

type recordedGrowth struct{ findings queryfindings.Findings }

func (g *recordedGrowth) FindingsGrew(findings queryfindings.Findings) { g.findings = findings }

func addressesOf(findings queryfindings.Findings) []string {
	addresses := make([]string, 0, len(findings.FoundDocuments))
	for _, document := range findings.FoundDocuments {
		addresses = append(addresses, document.Address)
	}

	return addresses
}

func TestASpreadKeepsOnlyTheDocumentsOfTheSiteOfTheQuery(t *testing.T) {
	t.Parallel()

	for text, want := range map[string][]string{
		"berlin site:example.com": {"https://example.com/", "http://docs.example.com/"},
		"berlin":                  addressesOf(findingsOfThreeSites),
	} {
		growth := &recordedGrowth{}
		findings := sitelimited.New(spreadThatGrowsOnce{}).SpreadOverPeers(
			t.Context(), queryreading.QueryFrom(text, yacymodel.Language{}), nil, growth,
		)

		if got := addressesOf(findings); !slices.Equal(got, want) {
			t.Errorf("%q found %v, want %v", text, got, want)
		}
		if got := addressesOf(growth.findings); !slices.Equal(got, want) {
			t.Errorf("%q grew by %v, want %v", text, got, want)
		}
	}
}
