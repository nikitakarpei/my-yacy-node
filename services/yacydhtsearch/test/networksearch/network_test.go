package networksearch_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/wallclock"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/documentrelevance"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/documentsordering/relevance"
	hedgedelaysconstant "github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/hedgedelays/constant"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/networksearch"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/pagecontents"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/pagereading"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/peerasks"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/peercallwire"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/peerchoice"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/peerdirectory"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/queryfindings"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/queryreading"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/queryspreads/peermatched"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/queryspreads/wordjoined"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/queryspreads/wordjoined/documentamounts"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/queryspreads/wordjoined/documentasks"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/queryspreads/wordjoined/leadingword"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/queryspreads/wordjoined/urlmetadataasks"
	replicacallsyacysearch "github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/replicacalls/yacysearch"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/searchquery"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/wordpartitionasks"
	"github.com/nikitakarpei/yacy-rwi-node/yacymodel"
	"github.com/nikitakarpei/yacy-rwi-node/yacymodel/urlhashtest"
	"github.com/nikitakarpei/yacy-rwi-node/yacyproto"
)

const (
	urlMetadataAsksPerDocument = 2
	networkName                = "freeworld"
	responseLimit              = 1 << 20
	peerCallsInFlight          = 48
	urlMetadataCallBudget      = 3 * time.Second
	searchCallBudget           = 3 * time.Second
	queryBudget                = 5 * time.Second
	peerResults                = 10
	directoryLimit             = 64
	recordCeiling              = 50
	compoundWordsCeiling       = 4
	pagesReadPerQueryCeiling   = 50
	pagesReadPerSiteCeiling    = pagesReadPerQueryCeiling

	networkRedundancy          = 2
	replicasCoveringAPartition = networkRedundancy
	hedgeDelay                 = 50 * time.Millisecond
	documentsToMatchCeiling    = 64
)

type silentDirectoryObserver struct{}

func (silentDirectoryObserver) PeerAdmitted(context.Context, yacymodel.Hash, int)               {}
func (silentDirectoryObserver) PeerAnswered(context.Context, yacymodel.Hash, string, time.Time) {}
func (silentDirectoryObserver) PeerWentSilent(context.Context, yacymodel.Hash)                  {}
func (silentDirectoryObserver) PeerDropped(context.Context, yacymodel.Hash)                     {}
func (silentDirectoryObserver) PeersKnown(context.Context, int, int, int)                       {}

type silentOutcome struct{}

func (silentOutcome) PeerCallWaitsForASlot(context.Context, string, peerasks.AskedFor) {}

func (silentOutcome) PeerCallTookASlot(
	context.Context, string, peerasks.AskedFor, time.Duration,
) {
}

func (silentOutcome) PeerAnsweredURLMetadata(context.Context, string, int, int, time.Duration) {}
func (silentOutcome) PeerSearchedDocuments(
	context.Context, string, int, int, time.Duration,
) {
}

func (silentOutcome) PeerRefused(
	context.Context, string, peerasks.AskedFor, int, int, time.Duration,
) {
}

func (silentOutcome) PeerUnreachable(
	context.Context, string, peerasks.AskedFor, int, error, time.Duration,
) {
}

func (silentOutcome) PeerAnswerUnreadable(
	context.Context, string, peerasks.AskedFor, int, error, time.Duration,
) {
}

func (silentOutcome) PeerHeadersLate(
	context.Context, string, peerasks.AskedFor, int, time.Duration,
) {
}

func (silentOutcome) PeerCallCancelled(
	context.Context, string, peerasks.AskedFor, int, time.Duration,
) {
}

type recordedQuery struct {
	performed     networksearch.PerformedNetworkSearch
	reachedNoPeer bool
}

func (r *recordedQuery) NetworkSearchPerformed(
	_ context.Context,
	search networksearch.PerformedNetworkSearch,
) {
	r.performed = search
}

func (r *recordedQuery) QueryReachedNoPeer(context.Context, searchquery.Query) {
	r.reachedNoPeer = true
}

type everyAskablePeer struct{}

func (everyAskablePeer) ChosenPeersPerQueryWordFor(
	_ context.Context,
	queryWords []yacymodel.Hash,
	askablePeers []peerdirectory.AskablePeer,
) peerchoice.ChosenPeersPerQueryWord {
	peersPerQueryWord := make(peerchoice.ChosenPeersPerQueryWord, 0, len(queryWords))
	for _, queryWord := range queryWords {
		peersPerQueryWord = append(peersPerQueryWord, peerchoice.ChosenPeersOfQueryWord{
			QueryWord:   queryWord,
			ChosenPeers: peersOfOnePartition(askablePeers),
		})
	}

	return peersPerQueryWord
}

func peersOfOnePartition(
	askablePeers []peerdirectory.AskablePeer,
) []peerchoice.ChosenPeer {
	chosenPeers := make([]peerchoice.ChosenPeer, 0, len(askablePeers))
	for _, peer := range askablePeers {
		chosenPeers = append(chosenPeers, peerchoice.ChosenPeer{Peer: peer, Partition: 0})
	}

	return chosenPeers
}

func peerHolding(t *testing.T, addresses ...string) string {
	t.Helper()

	metadataOfEachDocument := make([]yacymodel.URLMetadata, 0, len(addresses))
	for _, address := range addresses {
		hash := urlhashtest.URLHashOf(t, address)
		metadataOfEachDocument = append(
			metadataOfEachDocument,
			yacymodel.URLMetadata{Hash: hash, Address: address, Title: "Weather"},
		)
	}

	return peerHoldingTheMetadata(t, metadataOfEachDocument...)
}

func peerHoldingTheMetadata(t *testing.T, metadataOfEachDocument ...yacymodel.URLMetadata) string {
	t.Helper()

	resources := make([]yacyproto.SearchResource, 0, len(metadataOfEachDocument))
	for _, metadata := range metadataOfEachDocument {
		resources = append(resources, yacyproto.SearchResource{Metadata: metadata})
	}
	body := yacyproto.SearchResponse{
		Count:     len(resources),
		Resources: resources,
	}.Encode().Encode()

	server := httptest.NewServer(http.HandlerFunc(
		func(writer http.ResponseWriter, _ *http.Request) {
			_, _ = writer.Write([]byte(body))
		},
	))
	t.Cleanup(server.Close)

	return server.URL
}

func directoryAnsweringAt(t *testing.T, addresses ...string) *peerdirectory.Directory {
	t.Helper()

	directory := peerdirectory.New(
		peerdirectory.DirectoryLimits{Capacity: directoryLimit},
		time.Now,
		stalestFirst{},
		silentDirectoryObserver{},
	)
	port, err := yacymodel.ParsePort("8090")
	if err != nil {
		t.Fatalf("parse port: %v", err)
	}
	host, err := yacymodel.ParseHost("10.0.0.1")
	if err != nil {
		t.Fatalf("parse host: %v", err)
	}
	for index, address := range addresses {
		peer := yacymodel.WordHash(string(rune('a' + index)))
		directory.Admit(t.Context(), []yacymodel.Seed{{
			Hash:        peer,
			PrimaryHost: yacymodel.Some(host),
			Port:        yacymodel.Some(port),
		}})
		directory.ConfirmAnswering(t.Context(), peer, address)
	}

	return directory
}

type stalestFirst struct{}

func (stalestFirst) StalestPeersFirst(
	_ context.Context,
	members []peerdirectory.KnownPeer,
	candidates []peerdirectory.CandidatePeer,
) []yacymodel.Hash {
	stalest := make([]yacymodel.Hash, 0, len(members)+len(candidates))
	for _, candidate := range candidates {
		stalest = append(stalest, candidate.Hash)
	}
	for _, member := range members {
		stalest = append(stalest, member.Hash)
	}

	return stalest
}

func networkOver(
	t *testing.T,
	directory *peerdirectory.Directory,
	observer networksearch.NetworkSearchObserver,
) networksearch.Network {
	t.Helper()

	return networkSearching(t, directory, observer, peerMatchedSpread(t))
}

func peerMatchedSpread(t *testing.T) peermatched.Spread {
	t.Helper()

	return peermatched.New(wordPartitionAsks(t), peermatched.PeerMatchedSpreadObservers{})
}

func wordJoinedSpread(t *testing.T) wordjoined.Spread {
	t.Helper()

	return wordjoined.New(
		documentasks.New(
			wordPartitionAsks(t),
			ringPartitions(t),
			documentsToMatchCeiling,
			documentasks.DocumentAsksObservers{},
		),
		noRememberedQueryWordDocumentAmounts{},
		leadingword.New(documentamounts.NewFromCache(
			noRememberedQueryWordDocumentAmounts{}, documentamounts.FromCacheObservers{},
		)),
		urlmetadataasks.New(
			peerCalls(t),
			urlMetadataAskCeilingsAtTheMost(recordCeiling),
			urlmetadataasks.Cutoff{},
			wallclock.Clock{},
			urlMetadataAsksPerDocument,
			urlmetadataasks.URLMetadataLookupObservers{},
		),
		ringPartitions(t),
		wordjoined.WordJoinedSpreadObservers{},
	)
}

func wordPartitionAsks(t *testing.T) wordpartitionasks.Asks {
	t.Helper()

	return wordpartitionasks.New(
		replicacallsyacysearch.New(peerCalls(t), replicacallsyacysearch.Wants{
			Abstract:                true,
			MatchedDocumentsCeiling: yacymodel.Some(peerResults),
		}),
		hedgedelaysconstant.New(hedgeDelay),
		wallclock.Clock{},
		replicasCoveringAPartition,
		wordpartitionasks.WordPartitionAsksObservers{},
	)
}

func peerCalls(t *testing.T) peercallwire.Wire {
	t.Helper()

	return peercallwire.New(
		http.DefaultClient,
		wallclock.Clock{},
		peercallwire.SearchedNetwork{Name: networkName, RingPartitions: ringPartitions(t)},
		peercallwire.PeerCallLimits{
			MaxResponseBytes:      responseLimit,
			PeerCallsInFlight:     peerCallsInFlight,
			URLMetadataCallBudget: urlMetadataCallBudget,
			SearchCallBudget:      searchCallBudget,
		},
		silentOutcome{},
	)
}

func ringPartitions(t *testing.T) yacymodel.DHTRingPartitions {
	t.Helper()

	partitions, err := yacymodel.DHTRingPartitionsFromExponent(4)
	if err != nil {
		t.Fatalf("partitions from exponent: %v", err)
	}

	return partitions
}

func networkSearching(
	t *testing.T,
	directory *peerdirectory.Directory,
	observer networksearch.NetworkSearchObserver,
	querySpread networksearch.QuerySpread,
) networksearch.Network {
	t.Helper()

	return networkOrdering(t, directory, observer, querySpread, orderingInTheFoundOrder{})
}

type orderingInTheFoundOrder struct{}

func (orderingInTheFoundOrder) OrderedDocumentsOf(
	findings queryfindings.Findings,
) []queryfindings.FoundDocument {
	return findings.FoundDocuments
}

func networkOrdering(
	t *testing.T,
	directory *peerdirectory.Directory,
	observer networksearch.NetworkSearchObserver,
	querySpread networksearch.QuerySpread,
	documentsOrdering networksearch.DocumentsOrdering,
) networksearch.Network {
	t.Helper()

	return networksearch.New(
		directory,
		everyAskablePeer{},
		querySpread,
		pagesThatNoOneReads{},
		documentsOrdering,
		false,
		queryBudget,
		pagesReadPerQueryCeiling,
		pagesReadPerSiteCeiling,
		recordCeiling,
		compoundWordsCeiling,
		networksearch.NetworkSearchObservers{observer},
	)
}

type pagesThatNoOneReads struct{}

func (pages pagesThatNoOneReads) Start(_ []string) networksearch.PageReadingRun {
	return pages
}

func (pagesThatNoOneReads) ReadAhead(_ context.Context, _ []pagereading.PageToRead) {}

func (pagesThatNoOneReads) Read(
	_ context.Context,
	_ []pagereading.PageToRead,
) pagereading.PagesRead {
	return pagereading.PagesRead{}
}

func (pagesThatNoOneReads) Finish(_ context.Context) {}

func TestOneQueryCarriesBackWhatThePeersHold(t *testing.T) {
	t.Parallel()

	observer := &recordedQuery{}
	directory := directoryAnsweringAt(t, peerHolding(t, "https://a.example/"))
	network := networkOver(t, directory, observer)

	ranking, ranked := network.Search(
		t.Context(),
		queryreading.QueryFrom("berlin", yacymodel.Language{}),
	)

	if !ranked {
		t.Fatal("Search made no ranking, want one after asking the peers")
	}
	if len(ranking.Items) != 1 || ranking.Items[0].Address != "https://a.example/" {
		t.Fatalf("Search = %+v, want the address the peer holds", ranking.Items)
	}
	if observer.performed.AmountOfAskablePeers != 1 ||
		observer.performed.AmountOfItemsInRanking != 1 {
		t.Fatalf(
			"NetworkSearchPerformed = %+v, want one peer asked, answered and one item",
			observer.performed,
		)
	}
}

func TestARankedItemCarriesWhatThePeerReportedOfItsDocument(t *testing.T) {
	t.Parallel()

	hash := urlhashtest.URLHashOf(t, "https://a.example/weather")
	modified := yacymodel.NewCalendarDay(2026, time.March, 4)
	directory := directoryAnsweringAt(t, peerHoldingTheMetadata(t, yacymodel.URLMetadata{
		Hash:           hash,
		Address:        "https://a.example/weather",
		Title:          "Weather",
		Snippet:        "Rain in Berlin.",
		Modified:       yacymodel.Some(modified),
		FaviconAddress: "https://a.example/icon.png",
	}))
	network := networkOver(t, directory, &recordedQuery{})

	ranking, _ := network.Search(
		t.Context(),
		queryreading.QueryFrom("berlin", yacymodel.Language{}),
	)

	if len(ranking.Items) != 1 {
		t.Fatalf("Search = %+v, want the one document the peer holds", ranking.Items)
	}
	item := ranking.Items[0]
	published, _ := item.PublishedAt.Get()
	if item.Hash != hash || item.Title != "Weather" || item.Description != "Rain in Berlin." ||
		item.ImageAddress != "https://a.example/icon.png" || !published.Equal(modified.Time()) {
		t.Fatalf("the ranked item reads %+v, want what the peer reported", item)
	}
}

func TestARankingStopsAtTheRecordCeiling(t *testing.T) {
	t.Parallel()

	addresses := make([]string, 0, recordCeiling+1)
	for index := range recordCeiling + 1 {
		addresses = append(addresses, "https://a.example/"+strconv.Itoa(index))
	}
	directory := directoryAnsweringAt(t, peerHolding(t, addresses...))
	network := networkOver(t, directory, &recordedQuery{})

	ranking, _ := network.Search(
		t.Context(),
		queryreading.QueryFrom("berlin", yacymodel.Language{}),
	)

	if len(ranking.Items) != recordCeiling {
		t.Fatalf("Search carried %d items, want the ceiling %d", len(ranking.Items), recordCeiling)
	}
}

func TestAQueryThatReachesNoPeerMakesNoRankingAndReportsIt(t *testing.T) {
	t.Parallel()

	observer := &recordedQuery{}
	network := networkOver(t, directoryAnsweringAt(t), observer)

	ranking, ranked := network.Search(
		t.Context(),
		queryreading.QueryFrom("berlin", yacymodel.Language{}),
	)

	if ranked || len(ranking.Items) != 0 {
		t.Fatalf("Search = %+v, %t, want no ranking", ranking.Items, ranked)
	}
	if !observer.reachedNoPeer {
		t.Fatal("the observer heard nothing, want a query that reached no peer")
	}
}

func TestAnAddressTwoPeersHoldIsRankedOnce(t *testing.T) {
	t.Parallel()

	observer := &recordedQuery{}
	directory := directoryAnsweringAt(t,
		peerHolding(t, "https://a.example/", "https://shared.example/"),
		peerHolding(t, "https://shared.example/", "https://b.example/"),
	)
	network := networkOver(t, directory, observer)

	ranking, _ := network.Search(
		t.Context(),
		queryreading.QueryFrom("berlin", yacymodel.Language{}),
	)

	if len(ranking.Items) != 3 {
		t.Fatalf("Search = %+v, want the three addresses the two peers hold", ranking.Items)
	}
	if observer.performed.AmountOfFoundDocuments != 3 ||
		observer.performed.AmountOfItemsInRanking != 3 {
		t.Fatalf(
			"NetworkSearchPerformed = %+v, want three documents found and three ranked",
			observer.performed,
		)
	}
}

func TestAPeerThatRepliedHoldingNothingAnswersButSendsNoItem(t *testing.T) {
	t.Parallel()

	observer := &recordedQuery{}
	directory := directoryAnsweringAt(t,
		peerHolding(t),
		peerHolding(t, "https://a.example/"),
	)
	network := networkOver(t, directory, observer)

	network.Search(t.Context(), queryreading.QueryFrom("berlin", yacymodel.Language{}))

	if observer.performed.AmountOfAskablePeers != 2 ||
		observer.performed.AmountOfFoundDocuments != 1 {
		t.Fatalf(
			"NetworkSearchPerformed = %+v, want two chosen peers and one found document",
			observer.performed,
		)
	}
}

func TestADocumentOnePeerListsTwiceIsFoundOnce(t *testing.T) {
	t.Parallel()

	observer := &recordedQuery{}
	directory := directoryAnsweringAt(t, peerHolding(t, "https://a.example/", "https://a.example/"))
	network := networkSearching(t, directory, observer, peerMatchedSpread(t))

	network.Search(t.Context(), queryreading.QueryFrom("berlin", yacymodel.Language{}))

	if observer.performed.AmountOfAskablePeers != 1 ||
		observer.performed.AmountOfItemsInRanking != 1 ||
		observer.performed.AmountOfFoundDocuments != 1 {
		t.Fatalf(
			"NetworkSearchPerformed = %+v, want the document the peer listed twice found once",
			observer.performed,
		)
	}
}

type spreadFinding struct {
	findings queryfindings.Findings
}

func (s spreadFinding) SpreadOverPeers(
	_ context.Context,
	_ searchquery.Query,
	_ peerchoice.ChosenPeersPerQueryWord,
	_ queryfindings.Growth,
) queryfindings.Findings {
	return s.findings
}

func findingsOfTwoWords(t *testing.T, commonWordAddress, rareWordAddress string) spreadFinding {
	t.Helper()

	commonWordDocument := urlhashtest.URLHashOf(t, commonWordAddress)
	rareWordDocument := urlhashtest.URLHashOf(t, rareWordAddress)

	return spreadFinding{findings: queryfindings.Findings{
		QueryWords: []yacymodel.Hash{
			yacymodel.WordHash("berlin"), yacymodel.WordHash("kelondro"),
		},
		FoundDocuments: []queryfindings.FoundDocument{
			{
				Hash:    commonWordDocument,
				Address: commonWordAddress,
				Facts:   oneHitOfTheWord("berlin"),
			},
			{
				Hash:    rareWordDocument,
				Address: rareWordAddress,
				Facts:   oneHitOfTheWord("kelondro"),
			},
		},
		DocumentsHeldPerQueryWord: map[yacymodel.Hash]int{
			yacymodel.WordHash("berlin"):   100000,
			yacymodel.WordHash("kelondro"): 10,
		},
	}}
}

func oneHitOfTheWord(word string) queryfindings.DocumentFacts {
	return queryfindings.DocumentFacts{
		HitsPerQueryWord: map[yacymodel.Hash]int{yacymodel.WordHash(word): 1},
	}
}

func TestTheRankingByRelevancePutsTheRarerWordFirst(t *testing.T) {
	t.Parallel()

	common, rare := "https://common.example/", "https://rare.example/"
	network := networkOrdering(
		t,
		directoryAnsweringAt(t, peerHolding(t)),
		&recordedQuery{},
		findingsOfTwoWords(t, common, rare),
		relevance.New(
			documentrelevance.RelevanceScorerWeighedBy(
				documentrelevance.DefaultRelevanceWeights(),
			),
		),
	)

	ranking, _ := network.Search(
		t.Context(),
		queryreading.QueryFrom("berlin kelondro", yacymodel.Language{}),
	)

	if len(ranking.Items) != 2 || ranking.Items[0].Address != rare {
		t.Fatalf("the ranking reads %+v, want the document of the rarer word first", ranking.Items)
	}
}

type pagesHoldingTheWordOfOneDocument struct {
	address string
	word    string
	hits    int
}

func (p pagesHoldingTheWordOfOneDocument) Start(_ []string) networksearch.PageReadingRun {
	return p
}

func (pagesHoldingTheWordOfOneDocument) ReadAhead(
	_ context.Context,
	_ []pagereading.PageToRead,
) {
}

func (p pagesHoldingTheWordOfOneDocument) Read(
	_ context.Context,
	pagesWanted []pagereading.PageToRead,
) pagereading.PagesRead {
	pageContentsPerDocument := map[yacymodel.URLHash]pagecontents.PageContents{}
	for _, pageWanted := range pagesWanted {
		if pageWanted.Address != p.address {
			continue
		}
		pageContentsPerDocument[pageWanted.Document] = pagecontents.PageContents{
			HitsPerQueryWord: map[yacymodel.Hash]int{yacymodel.WordHash(p.word): p.hits},
			AmountOfWords:    p.hits,
		}
	}

	return pagereading.PagesRead{PageContentsPerDocument: pageContentsPerDocument}
}

func (pagesHoldingTheWordOfOneDocument) Finish(_ context.Context) {}

func TestTheRankingByRelevanceFollowsTheWordsReadFromThePages(t *testing.T) {
	t.Parallel()

	common, rare := "https://common.example/", "https://rare.example/"
	network := networksearch.New(
		directoryAnsweringAt(t, peerHolding(t)),
		everyAskablePeer{},
		findingsOfTwoWords(t, common, rare),
		pagesHoldingTheWordOfOneDocument{address: common, word: "kelondro", hits: 50},
		relevance.New(
			documentrelevance.RelevanceScorerWeighedBy(
				documentrelevance.DefaultRelevanceWeights(),
			),
		),
		false,
		queryBudget,
		pagesReadPerQueryCeiling,
		pagesReadPerSiteCeiling,
		recordCeiling,
		compoundWordsCeiling,
		networksearch.NetworkSearchObservers{&recordedQuery{}},
	)

	ranking, _ := network.Search(
		t.Context(),
		queryreading.QueryFrom("berlin kelondro", yacymodel.Language{}),
	)

	if len(ranking.Items) != 2 || ranking.Items[0].Address != common {
		t.Fatalf(
			"the ranking reads %+v, want the document whose page holds the rarer word first",
			ranking.Items,
		)
	}
}

func TestHidingUnreadResultsRanksOnlyTheDocumentWhosePageWasRead(t *testing.T) {
	t.Parallel()

	common, rare := "https://common.example/", "https://rare.example/"
	network := networksearch.New(
		directoryAnsweringAt(t, peerHolding(t)),
		everyAskablePeer{},
		findingsOfTwoWords(t, common, rare),
		pagesHoldingTheWordOfOneDocument{address: rare, word: "kelondro", hits: 5},
		orderingInTheFoundOrder{},
		true,
		queryBudget,
		pagesReadPerQueryCeiling,
		pagesReadPerSiteCeiling,
		recordCeiling,
		compoundWordsCeiling,
		networksearch.NetworkSearchObservers{&recordedQuery{}},
	)

	ranking, _ := network.Search(
		t.Context(),
		queryreading.QueryFrom("berlin kelondro", yacymodel.Language{}),
	)

	if len(ranking.Items) != 1 || ranking.Items[0].Address != rare {
		t.Fatalf(
			"the ranking reads %+v, want only the document whose page was read",
			ranking.Items,
		)
	}
}

type pagesRecordingTheirAddresses struct {
	addresses *[]string
}

func (p pagesRecordingTheirAddresses) Start(_ []string) networksearch.PageReadingRun {
	return p
}

func (pagesRecordingTheirAddresses) ReadAhead(_ context.Context, _ []pagereading.PageToRead) {}

func (p pagesRecordingTheirAddresses) Read(
	_ context.Context,
	pagesWanted []pagereading.PageToRead,
) pagereading.PagesRead {
	for _, pageWanted := range pagesWanted {
		*p.addresses = append(*p.addresses, pageWanted.Address)
	}

	return pagereading.PagesRead{}
}

func (pagesRecordingTheirAddresses) Finish(_ context.Context) {}

func TestNoMorePagesOfOneSiteAreReadThanItsShareUnlessTheQueryNamesASite(t *testing.T) {
	t.Parallel()

	addresses := []string{
		"https://spam.example/1",
		"https://spam.example/2",
		"https://spam.example/3",
		"https://other.example/",
	}
	foundDocuments := make([]queryfindings.FoundDocument, 0, len(addresses))
	for _, address := range addresses {
		foundDocuments = append(foundDocuments, queryfindings.FoundDocument{
			Hash:    urlhashtest.URLHashOf(t, address),
			Address: address,
			Facts:   oneHitOfTheWord("berlin"),
		})
	}
	twoPagesOfASite := []string{
		"https://spam.example/1", "https://spam.example/2", "https://other.example/",
	}
	for text, want := range map[string][]string{
		"berlin":                   twoPagesOfASite,
		"berlin site:spam.example": addresses,
	} {
		var addressesRead []string
		network := networksearch.New(
			directoryAnsweringAt(t, peerHolding(t)),
			everyAskablePeer{},
			spreadFinding{findings: queryfindings.Findings{
				QueryWords:     []yacymodel.Hash{yacymodel.WordHash("berlin")},
				FoundDocuments: foundDocuments,
			}},
			pagesRecordingTheirAddresses{addresses: &addressesRead},
			orderingInTheFoundOrder{},
			false,
			queryBudget,
			pagesReadPerQueryCeiling,
			2,
			recordCeiling,
			compoundWordsCeiling,
			networksearch.NetworkSearchObservers{&recordedQuery{}},
		)

		network.Search(t.Context(), queryreading.QueryFrom(text, yacymodel.Language{}))

		if !slices.Equal(addressesRead, want) {
			t.Errorf("the pages read for %q are %v, want %v", text, addressesRead, want)
		}
	}
}

type pagesThatMovedTo struct {
	pagesThatNoOneReads
	address string
}

func (p pagesThatMovedTo) Start(_ []string) networksearch.PageReadingRun { return p }

func (p pagesThatMovedTo) Read(
	_ context.Context,
	pagesWanted []pagereading.PageToRead,
) pagereading.PagesRead {
	pageContentsPerDocument := map[yacymodel.URLHash]pagecontents.PageContents{}
	for _, page := range pagesWanted {
		pageContentsPerDocument[page.Document] = pagecontents.PageContents{Address: p.address}
	}

	return pagereading.PagesRead{PageContentsPerDocument: pageContentsPerDocument}
}

func TestADocumentWhosePageMovedToAnotherSiteLeavesTheRankingOfOneSite(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]int{"berlin": 1, "berlin site:example.com": 0} {
		network := networksearch.New(
			directoryAnsweringAt(t, peerHolding(t)),
			everyAskablePeer{},
			spreadFinding{findings: findingsOfTheAddress(t, "https://example.com/")},
			pagesThatMovedTo{address: "https://other.example/"},
			orderingInTheFoundOrder{},
			false,
			queryBudget,
			pagesReadPerQueryCeiling,
			pagesReadPerSiteCeiling,
			recordCeiling,
			compoundWordsCeiling,
			networksearch.NetworkSearchObservers{&recordedQuery{}},
		)

		ranking, _ := network.Search(
			t.Context(), queryreading.QueryFrom(text, yacymodel.Language{}),
		)

		if len(ranking.Items) != want {
			t.Errorf("%q ranks %+v, want %d items", text, ranking.Items, want)
		}
	}
}

type pagesOfOneDocumentWithdrawn struct {
	address string
}

func (p pagesOfOneDocumentWithdrawn) Start(_ []string) networksearch.PageReadingRun {
	return p
}

func (pagesOfOneDocumentWithdrawn) ReadAhead(_ context.Context, _ []pagereading.PageToRead) {}

func (p pagesOfOneDocumentWithdrawn) Read(
	_ context.Context,
	pagesWanted []pagereading.PageToRead,
) pagereading.PagesRead {
	withdrawnDocuments := map[yacymodel.URLHash]struct{}{}
	for _, pageWanted := range pagesWanted {
		if pageWanted.Address == p.address {
			withdrawnDocuments[pageWanted.Document] = struct{}{}
		}
	}

	return pagereading.PagesRead{WithdrawnDocuments: withdrawnDocuments}
}

func (pagesOfOneDocumentWithdrawn) Finish(_ context.Context) {}

func TestADocumentWhosePageIsWithdrawnLeavesTheRanking(t *testing.T) {
	t.Parallel()

	common, rare := "https://common.example/", "https://rare.example/"
	network := networksearch.New(
		directoryAnsweringAt(t, peerHolding(t)),
		everyAskablePeer{},
		findingsOfTwoWords(t, common, rare),
		pagesOfOneDocumentWithdrawn{address: common},
		orderingInTheFoundOrder{},
		false,
		queryBudget,
		pagesReadPerQueryCeiling,
		pagesReadPerSiteCeiling,
		recordCeiling,
		compoundWordsCeiling,
		networksearch.NetworkSearchObservers{&recordedQuery{}},
	)

	ranking, _ := network.Search(
		t.Context(),
		queryreading.QueryFrom("berlin kelondro", yacymodel.Language{}),
	)

	if len(ranking.Items) != 1 || ranking.Items[0].Address != rare {
		t.Fatalf(
			"the ranking reads %+v, want only the document whose page is not gone",
			ranking.Items,
		)
	}
}

type recordedBudgets struct {
	spread      time.Duration
	pageReading time.Duration
}

type spreadRecordingTheBudgetItGets struct {
	findings queryfindings.Findings
	recorded *recordedBudgets
}

func (s spreadRecordingTheBudgetItGets) SpreadOverPeers(
	ctx context.Context,
	_ searchquery.Query,
	_ peerchoice.ChosenPeersPerQueryWord,
	_ queryfindings.Growth,
) queryfindings.Findings {
	s.recorded.spread = budgetLeftIn(ctx)

	return s.findings
}

type pagesRecordingTheBudgetTheyGet struct {
	recorded *recordedBudgets
}

func (p pagesRecordingTheBudgetTheyGet) Start(_ []string) networksearch.PageReadingRun {
	return p
}

func (pagesRecordingTheBudgetTheyGet) ReadAhead(_ context.Context, _ []pagereading.PageToRead) {}

func (p pagesRecordingTheBudgetTheyGet) Read(
	ctx context.Context,
	_ []pagereading.PageToRead,
) pagereading.PagesRead {
	p.recorded.pageReading = budgetLeftIn(ctx)

	return pagereading.PagesRead{}
}

func (pagesRecordingTheBudgetTheyGet) Finish(_ context.Context) {}

func budgetLeftIn(ctx context.Context) time.Duration {
	deadline, bounded := ctx.Deadline()
	if !bounded {
		return 0
	}

	return time.Until(deadline)
}

func networkRecordingItsBudgets(
	t *testing.T,
	recorded *recordedBudgets,
) networksearch.Network {
	t.Helper()

	return networksearch.New(
		directoryAnsweringAt(t, peerHolding(t)),
		everyAskablePeer{},
		spreadRecordingTheBudgetItGets{
			findings: findingsOfTwoWords(t, "https://a.example/", "https://b.example/").findings,
			recorded: recorded,
		},
		pagesRecordingTheBudgetTheyGet{recorded: recorded},
		orderingInTheFoundOrder{},
		false,
		queryBudget,
		pagesReadPerQueryCeiling,
		pagesReadPerSiteCeiling,
		recordCeiling,
		compoundWordsCeiling,
		networksearch.NetworkSearchObservers{&recordedQuery{}},
	)
}

const budgetReadingTolerance = 500 * time.Millisecond

func TestTheQuerySpreadAndThePagesShareTheWholeQueryBudget(t *testing.T) {
	t.Parallel()

	recorded := &recordedBudgets{}
	network := networkRecordingItsBudgets(t, recorded)

	network.Search(t.Context(), queryreading.QueryFrom("berlin kelondro", yacymodel.Language{}))

	if recorded.spread < queryBudget-budgetReadingTolerance {
		t.Fatalf("the spread got %v, want the query budget of %v", recorded.spread, queryBudget)
	}
	if recorded.pageReading < queryBudget-budgetReadingTolerance {
		t.Fatalf(
			"the pages got %v, want what is left of the query budget of %v",
			recorded.pageReading, queryBudget,
		)
	}
}

func peerListingTheAddressForEachWord(t *testing.T, address string, words ...string) string {
	t.Helper()

	documentHash := urlhashtest.URLHashOf(t, address)
	documentsPerWord := make(map[yacymodel.Hash]yacymodel.URLHashes, len(words))
	documentsHeldPerWord := make(map[yacymodel.Hash]int, len(words))
	for _, word := range words {
		documentsPerWord[yacymodel.WordHash(word)] = yacymodel.URLHashesFrom(documentHash)
		documentsHeldPerWord[yacymodel.WordHash(word)] = 1
	}
	body := yacyproto.SearchResponse{
		Count: 1,
		Resources: []yacyproto.SearchResource{{
			Metadata: yacymodel.URLMetadata{
				Hash: documentHash, Address: address, Title: "Weather",
			},
		}},
		IndexAbstract: documentsPerWord,
		IndexCount:    documentsHeldPerWord,
	}.Encode().Encode()

	server := httptest.NewServer(http.HandlerFunc(
		func(writer http.ResponseWriter, _ *http.Request) {
			_, _ = writer.Write([]byte(body))
		},
	))
	t.Cleanup(server.Close)

	return server.URL
}

func TestAQueryOfTwoWordsCarriesBackWhatTheReplicasListForBothWords(t *testing.T) {
	t.Parallel()

	const address = "https://a.example/"
	observer := &recordedQuery{}
	directory := directoryAnsweringAt(t, slices.Repeat(
		[]string{peerListingTheAddressForEachWord(t, address, "berlin", "kelondro")},
		directoryLimit,
	)...)
	network := networkSearching(t, directory, observer, wordJoinedSpread(t))

	ranking, ranked := network.Search(
		t.Context(),
		queryreading.QueryFrom("berlin kelondro", yacymodel.Language{}),
	)

	if !ranked {
		t.Fatal("Search made no ranking, want one after asking the peers")
	}
	if len(ranking.Items) != 1 || ranking.Items[0].Address != address {
		t.Fatalf("Search = %+v, want the address the replicas list for both words", ranking.Items)
	}
	if observer.performed.AmountOfItemsInRanking != 1 {
		t.Fatalf(
			"NetworkSearchPerformed = %+v, want the one item both words joined on",
			observer.performed,
		)
	}
}

func TestAQueryOfTwoWordsCarriesBackWhatAReplicaListsForTheirCompoundWord(t *testing.T) {
	t.Parallel()

	const address = "https://a.example/"
	directory := directoryAnsweringAt(t, slices.Repeat(
		[]string{peerListingTheAddressForEachWord(t, address, "berlinkelondro")},
		directoryLimit,
	)...)
	network := networkSearching(t, directory, &recordedQuery{}, wordJoinedSpread(t))

	ranking, _ := network.Search(
		t.Context(),
		queryreading.QueryFrom("berlin kelondro", yacymodel.Language{}),
	)

	if len(ranking.Items) != 1 || ranking.Items[0].Address != address {
		t.Fatalf(
			"Search = %+v, want the address the replica lists for the compound word",
			ranking.Items,
		)
	}
}

type noRememberedQueryWordDocumentAmounts struct{}

func (noRememberedQueryWordDocumentAmounts) DocumentAmountsOf(
	context.Context,
	[]yacymodel.Hash,
) map[yacymodel.Hash]int {
	return nil
}

func (noRememberedQueryWordDocumentAmounts) Remember(context.Context, map[yacymodel.Hash]int) {}

type urlMetadataAskCeilingsAtTheMost int

func (mostDocuments urlMetadataAskCeilingsAtTheMost) CeilingOf(context.Context, string) int {
	return int(mostDocuments)
}

func (pagesThatNoOneReads) Abandon(_ []pagereading.PageToRead) {}

func (pagesHoldingTheWordOfOneDocument) Abandon(_ []pagereading.PageToRead) {}

func (pagesRecordingTheirAddresses) Abandon(_ []pagereading.PageToRead) {}

func (pagesOfOneDocumentWithdrawn) Abandon(_ []pagereading.PageToRead) {}

func (pagesRecordingTheBudgetTheyGet) Abandon(_ []pagereading.PageToRead) {}
