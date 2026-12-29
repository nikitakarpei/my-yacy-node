package searchpages_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchpages"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
	"github.com/nikitakarpei/yacy-rwi-node/webuistyle"
)

type fakeSource struct {
	asked  *[]searchqueries.Search
	report searchresults.SourceReport
}

var failedSource = fakeSource{
	report: searchresults.SourceReport{State: searchresults.SourceFailure},
}

func reportOf(results ...searchresults.Result) searchresults.SourceReport {
	return searchresults.SourceReport{Results: results}
}

type fakeResultLists struct {
	sources         map[searchqueries.Source]fakeSource
	orderingFailure bool
}

func (l fakeResultLists) ListFor(
	_ context.Context,
	search searchqueries.Search,
) searchresults.ResultList {
	list := searchresults.ResultList{
		SourceReports:   map[string]searchresults.SourceReport{},
		OrderingFailure: l.orderingFailure,
	}
	resultsOfSources := make([]searchresults.SourceResults, 0, len(search.Sources))
	for _, source := range search.Sources {
		if asked := l.sources[source].asked; asked != nil {
			*asked = append(*asked, search)
		}
		report := l.sources[source].report
		list.SourceReports[string(source)] = report
		resultsOfSources = append(resultsOfSources, searchresults.SourceResults{
			Source: string(source), Results: report.Results,
		})
	}
	list.Results = searchresults.MergedResultsFrom(resultsOfSources)
	return list
}

var (
	crawledPagesSource = searchpages.OfferedSource{Shortcut: "ct", Name: "your crawled pages"}
	yacyNetworkSource  = searchpages.OfferedSource{Shortcut: "ya", Name: "the YaCy network"}
)

type prefixedResultLinks struct{}

func (prefixedResultLinks) LinkFor(page string) string {
	return "/visit?url=" + page
}

type recordingObserver struct {
	failures []error
	lock     sync.Mutex
}

func (o *recordingObserver) PageRenderFailed(_ context.Context, err error) {
	o.lock.Lock()
	defer o.lock.Unlock()
	o.failures = append(o.failures, err)
}

func TestTheFrontPageShowsOnlyTheSearchBoxAndItsOperators(t *testing.T) {
	var asked []searchqueries.Search
	handler := searchPagesWith(
		fakeSource{asked: &asked},
		fakeSource{asked: &asked},
	)

	page := bodyOf(t, handler, "/")

	assertContains(
		t,
		page,
		`name="q"`,
		"<title>Search</title>",
		`class="operators" open`,
		"!ct",
		"!ya",
		":de",
	)
	assertLacks(t, page, "No results.", `class="result"`)
	if len(asked) != 0 {
		t.Errorf("sources were asked %v, want no search", asked)
	}
}

func TestAResultOpensItsPageInANewTab(t *testing.T) {
	handler := searchPagesWith(
		fakeSource{report: reportOf(searchresults.Result{
			Title: "Crawled", Address: "https://www.crawled.example/", Snippet: "about yacy",
		})},
		fakeSource{},
	)

	page := bodyOf(t, handler, "/search?q=yacy")

	if opened := strings.Count(page, `target="_blank"`); opened != 2 {
		t.Errorf(
			"page has %d links that open a new tab, want the title and the address of the result",
			opened,
		)
	}
}

func TestTheResultsPageMergesTheSourcesThroughTheResultLinks(t *testing.T) {
	handler := searchPagesWith(
		fakeSource{report: reportOf(searchresults.Result{
			Title: "Crawled", Address: "https://www.crawled.example/", Snippet: "about yacy",
		})},
		fakeSource{report: reportOf(searchresults.Result{
			Title: "Network", Address: "https://network.example/page", Snippet: "YaCy & peers",
		})},
	)

	page := bodyOf(t, handler, "/search?q=yacy")

	assertContains(t, page,
		"<title>yacy</title>",
		`href="/visit?url=https://www.crawled.example/"`,
		">crawled.example<",
		">network.example/page<",
		"about <b>yacy</b>",
		"<b>YaCy</b> &amp; peers",
	)
	if strings.Index(page, "Crawled") > strings.Index(page, "Network") {
		t.Error("network result shows before the crawled result, want the crawled one first")
	}
	assertLacks(t, page, "No results.", `rel="next"`, `rel="prev"`, `class="operators" open`)
}

func TestTheSearchAsksOnlyTheSourcesOfItsOperators(t *testing.T) {
	var crawledAsks, networkAsks []searchqueries.Search
	handler := searchPagesWith(
		fakeSource{asked: &crawledAsks},
		fakeSource{asked: &networkAsks},
	)

	bodyOf(t, handler, "/search?q=!ct+yacy")

	if len(crawledAsks) != 1 || len(networkAsks) != 0 {
		t.Errorf("asked crawled %d times and network %d times, want crawled once",
			len(crawledAsks), len(networkAsks))
	}
}

func TestASearchWithoutResultsSaysSo(t *testing.T) {
	handler := searchPagesWith(fakeSource{}, fakeSource{})

	assertContains(t, bodyOf(t, handler, "/search?q=nothing"), "No results.")
}

func TestASourceThatFailedHasANoticeAboveTheOtherResults(t *testing.T) {
	handler := searchPagesWith(
		fakeSource{report: reportOf(searchresults.Result{
			Title: "Crawled", Address: "https://crawled.example/",
		})},
		failedSource,
	)

	page := bodyOf(t, handler, "/search?q=yacy")

	assertContains(t, page, "Failed to search the YaCy network.", "Crawled")
	assertLacks(t, page, "Failed to search your crawled pages.")
}

func TestASearchWhoseSourcesAllFailedShowsOnlyTheNotices(t *testing.T) {
	handler := searchPagesWith(failedSource, failedSource)

	page := bodyOf(t, handler, "/search?q=yacy")

	assertContains(t, page,
		"Failed to search your crawled pages.", "Failed to search the YaCy network.")
	assertLacks(t, page, "No results.")
}

func TestASourceThatIsIncompleteOrPausedHasANotice(t *testing.T) {
	handler := searchPagesWith(
		fakeSource{report: searchresults.SourceReport{
			State:   searchresults.PartOfResults,
			Results: []searchresults.Result{{Title: "Crawled", Address: "https://a.example/"}},
		}},
		fakeSource{report: searchresults.SourceReport{
			State:    searchresults.SourcePause,
			PauseEnd: time.Date(2026, 5, 4, 15, 4, 0, 0, time.UTC),
		}},
	)

	assertContains(t, bodyOf(t, handler, "/search?q=yacy"),
		"Got only a part of the results of your crawled pages.", "Crawled",
		"Search of the YaCy network is paused until 2026-05-04 15:04 UTC.",
	)
}

func TestAFailedOrderingHasANoticeAboveTheResults(t *testing.T) {
	handler := searchpages.New(
		[]searchpages.OfferedSource{yacyNetworkSource},
		fakeResultLists{orderingFailure: true, sources: map[searchqueries.Source]fakeSource{
			"ya": {report: reportOf(searchresults.Result{Title: "T", Address: "http://a.example"})},
		}},
		prefixedResultLinks{},
		webuistyle.TabBar{},
		&recordingObserver{},
	)

	assertContains(t, bodyOf(t, handler, "/search?q=yacy"),
		"Failed to order the results.", ">T</a>")
}

func TestAnExplicitSourceSaysSoAndIsNotAskedWithoutItsOperator(t *testing.T) {
	var asked []searchqueries.Search
	handler := searchpages.New(
		[]searchpages.OfferedSource{{
			Shortcut: "br", Name: "Brave", Explicit: true,
		}},
		fakeResultLists{sources: map[searchqueries.Source]fakeSource{"br": {asked: &asked}}},
		prefixedResultLinks{},
		webuistyle.TabBar{},
		&recordingObserver{},
	)

	page := bodyOf(t, handler, "/search?q=yacy")

	assertContains(t, page, "only Brave, which no search without this operator asks",
		"No source searches without its operator.")
	assertLacks(t, page, "No results.")
	if len(asked) != 0 {
		t.Errorf("asked %v, want no search", asked)
	}
}

func TestASourceThatFillsThePageLinksTheNextPageAndALaterPageThePreviousOne(t *testing.T) {
	fullRanking := make([]searchresults.Result, 0, 5*searchresults.ResultsPerPage)
	for position := range 5 * searchresults.ResultsPerPage {
		fullRanking = append(fullRanking, searchresults.Result{
			Address: fmt.Sprintf("https://example.org/%d", position),
		})
	}
	handler := searchPagesWith(fakeSource{report: reportOf(fullRanking...)}, fakeSource{})

	firstPage := bodyOf(t, handler, "/search?q=!ct+yacy")
	secondPage := bodyOf(t, handler, "/search?q=!ct+yacy&page=2")
	thirdPage := bodyOf(t, handler, "/search?q=!ct+yacy&page=3")

	assertContains(t, firstPage, `href="/search?page=2&amp;q=%21ct&#43;yacy" rel="next"`)
	assertLacks(t, firstPage, `rel="prev"`)
	assertContains(t, secondPage,
		"<title>!ct yacy – page 2</title>",
		`href="/search?q=%21ct&#43;yacy" rel="prev"`,
	)
	assertContains(t, thirdPage, `href="/search?page=2&amp;q=%21ct&#43;yacy" rel="prev"`)
}

func TestAShortWordIsNotHighlighted(t *testing.T) {
	handler := searchPagesWith(
		fakeSource{report: reportOf(searchresults.Result{
			Address: "https://example.org/", Snippet: "a yacy peer",
		})},
		fakeSource{},
	)

	assertContains(t, bodyOf(t, handler, "/search?q=a+yacy"), "a <b>yacy</b> peer")
}

func TestASourceThatIsNotOfferedHasNoOperatorAndItsShortcutIsAQueryWord(t *testing.T) {
	var asked []searchqueries.Search
	handler := searchpages.New(
		[]searchpages.OfferedSource{yacyNetworkSource},
		fakeResultLists{sources: map[searchqueries.Source]fakeSource{"ya": {asked: &asked}}},
		prefixedResultLinks{},
		webuistyle.TabBar{},
		&recordingObserver{},
	)

	page := bodyOf(t, handler, "/search?q=!ct+yacy")

	assertContains(t, page, "!ya")
	assertLacks(t, page, "<dt>!ct</dt>", "crawled pages")
	if len(asked) != 1 || asked[0].Text() != "!ct yacy" {
		t.Errorf("asked %v, want the YaCy network asked for the shortcut as a word", asked)
	}
}

func TestTheOpenSearchDescriptionSearchesThisPage(t *testing.T) {
	handler := searchPagesWith(fakeSource{}, fakeSource{})

	description := bodyOf(t, handler, "/opensearch.xml")

	assertContains(t, description,
		"<ShortName>search.example:8097</ShortName>",
		`template="http://search.example:8097/search?q={searchTerms}"`,
	)
}

func TestTheOpenSearchDescriptionBehindAnHTTPSProxySearchesOverHTTPS(t *testing.T) {
	handler := searchPagesWith(fakeSource{}, fakeSource{})
	request := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		"http://search.example/opensearch.xml",
		nil,
	)
	request.Header.Set("X-Forwarded-Proto", "https")
	answer := httptest.NewRecorder()

	handler.ServeHTTP(answer, request)

	assertContains(t, answer.Body.String(), `template="https://search.example/search?q=`)
}

func TestThePageServesItsStyleSheet(t *testing.T) {
	handler := searchPagesWith(fakeSource{}, fakeSource{})

	assertContains(t, bodyOf(t, handler, "/static/search.css"), ".result")
}

func TestThePageLinksTheWebUIStylesheetAndServesIt(t *testing.T) {
	handler := searchPagesWith(fakeSource{}, fakeSource{})

	assertContains(t, bodyOf(t, handler, "/"), `href="`+webuistyle.StylesheetPath+`"`)
	assertContains(t, bodyOf(t, handler, webuistyle.StylesheetPath), "--webui-accent")
}

func TestEveryPageShowsTheTabBar(t *testing.T) {
	handler := searchpages.New(
		[]searchpages.OfferedSource{yacyNetworkSource},
		fakeResultLists{sources: map[searchqueries.Source]fakeSource{"ya": {}}},
		prefixedResultLinks{},
		webuistyle.TabBar{Tabs: []webuistyle.Tab{
			{Title: "Search", URL: "http://search.example", Current: true},
			{Title: "Crawls", URL: "http://crawls.example"},
		}},
		&recordingObserver{},
	)

	for _, target := range []string{"/", "/search?q=yacy"} {
		assertContains(t, bodyOf(t, handler, target),
			`<a href="http://search.example" aria-current="page">Search</a>`,
			`<a href="http://crawls.example">Crawls</a>`,
		)
	}
}

func TestAPageWithoutATabBarShowsNone(t *testing.T) {
	handler := searchPagesWith(fakeSource{}, fakeSource{})

	assertLacks(t, bodyOf(t, handler, "/"), "webui-tabs")
}

func searchPagesWith(crawledPages, yacyNetwork fakeSource) http.Handler {
	return searchpages.New(
		[]searchpages.OfferedSource{
			crawledPagesSource, yacyNetworkSource,
		},
		fakeResultLists{sources: map[searchqueries.Source]fakeSource{
			"ct": crawledPages, "ya": yacyNetwork,
		}},
		prefixedResultLinks{},
		webuistyle.TabBar{},
		&recordingObserver{},
	)
}

func bodyOf(t *testing.T, handler http.Handler, target string) string {
	t.Helper()
	answer := httptest.NewRecorder()
	handler.ServeHTTP(
		answer,
		httptest.NewRequestWithContext(
			t.Context(),
			http.MethodGet,
			"http://search.example:8097"+target,
			nil,
		),
	)
	if answer.Code != http.StatusOK {
		t.Fatalf("GET %s answered %d", target, answer.Code)
	}
	body, err := io.ReadAll(answer.Body)
	if err != nil {
		t.Fatalf("read %s: %v", target, err)
	}
	return string(body)
}

func assertContains(t *testing.T, body string, wantedTexts ...string) {
	t.Helper()
	for _, text := range wantedTexts {
		if !strings.Contains(body, text) {
			t.Errorf("body lacks %q:\n%s", text, body)
		}
	}
}

func assertLacks(t *testing.T, body string, unwantedTexts ...string) {
	t.Helper()
	for _, text := range unwantedTexts {
		if strings.Contains(body, text) {
			t.Errorf("body holds %q:\n%s", text, body)
		}
	}
}
