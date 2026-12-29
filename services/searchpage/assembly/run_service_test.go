package searchpageassembly_test

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	searchpage "github.com/nikitakarpei/yacy-rwi-node/searchpage/assembly"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceentries"
	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/servergroup"
)

func TestRunServiceServesTheResultsOfBothSourcesAndRelaysVisits(t *testing.T) {
	corpusText := serverAnswering(t, `{"matches":[{"url":"https://crawled.example/",`+
		`"title":"Crawled page","snippet":"crawled"}]}`)
	yacySearch := serverAnswering(t, `{"channels":[{"items":[{"link":"https://network.example/",`+
		`"title":"Network page","description":"network"}]}]}`)
	visitCrawl := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://crawled.example/", http.StatusFound)
	}))
	t.Cleanup(visitCrawl.Close)
	registry := prometheus.NewRegistry()

	pageURL := runService(t, searchpage.ServiceConfig{
		Sources:            sourcesAt(t, corpusText.URL, yacySearch.URL),
		Ordering:           defaultOrdering,
		ResultListLifetime: time.Minute,
		VisitCrawl: &searchpage.VisitCrawlConfig{
			URL:          urlOf(t, visitCrawl.URL),
			LinkSecret:   "secret",
			LinkLifetime: time.Hour,
		},
	}, registry)

	page := bodyAt(t, pageURL+"/search?q=page")
	for _, text := range []string{"Crawled page", "Network page", `href="/visit?`} {
		if !strings.Contains(page, text) {
			t.Errorf("results page lacks %q:\n%s", text, page)
		}
	}
	if destination := redirectOf(
		t,
		pageURL+"/visit?url=https%3A%2F%2Fcrawled.example%2F",
	); destination != "https://crawled.example/" {
		t.Errorf("visit redirected to %q, want the crawled page", destination)
	}
	if !hasMetricFamily(t, registry, "searchpage_info") {
		t.Error("registry lacks searchpage_info")
	}
}

func TestRunServiceWithOnlyTheYaCyNetworkLinksResultsStraightToTheirPages(t *testing.T) {
	yacySearch := serverAnswering(t, `{"channels":[{"items":[{"link":"https://network.example/",`+
		`"title":"Network page","description":"network"}]}]}`)

	pageURL := runService(t, searchpage.ServiceConfig{
		Sources:            sourcesAt(t, "", yacySearch.URL),
		Ordering:           defaultOrdering,
		ResultListLifetime: time.Minute,
	}, prometheus.NewRegistry())

	page := bodyAt(t, pageURL+"/search?q=page")
	for _, text := range []string{`href="https://network.example/"`, "<dt>!ya</dt>"} {
		if !strings.Contains(page, text) {
			t.Errorf("results page lacks %q:\n%s", text, page)
		}
	}
	if strings.Contains(page, "<dt>!ct</dt>") {
		t.Errorf("results page offers the crawled pages:\n%s", page)
	}
	if status := statusOf(t, pageURL+"/visit?url=https%3A%2F%2Fnetwork.example%2F"); status !=
		http.StatusNotFound {
		t.Errorf("visit answered %d, want no visit route", status)
	}
}

var defaultOrdering = searchpage.OrderingConfig{Plugin: searchpage.DefaultOrderingPlugin}

func TestRunServiceStopsOverAnOrderingThatItCannotUse(t *testing.T) {
	err := searchpage.RunService(
		t.Context(),
		searchpage.ServiceConfig{
			Sources: sourcesAt(t, "", "http://127.0.0.1:1"),
			Ordering: searchpage.OrderingConfig{
				Plugin: searchpage.DefaultOrderingPlugin, Settings: []byte(`{"weights":{"br":1}}`),
			},
		},
		searchpage.Listeners{Page: listenerFor(t)},
		(&net.Dialer{}).DialContext,
		os.DirFS(pluginDirectory),
		prometheus.NewRegistry(),
	)

	if err == nil || !strings.Contains(err.Error(), "ordering") {
		t.Errorf("RunService = %v, want the ordering named", err)
	}
}

func TestRunServiceStopsOverAPluginThatItCannotUse(t *testing.T) {
	sources := sourcesAt(t, "", "http://127.0.0.1:1")
	sources[0].Settings = []byte(`{"color":"red"}`)
	listeners := searchpage.Listeners{Page: listenerFor(t)}

	err := searchpage.RunService(
		t.Context(),
		searchpage.ServiceConfig{Sources: sources, PluginCacheDirectory: pluginCacheDirectory},
		listeners,
		(&net.Dialer{}).DialContext,
		os.DirFS(pluginDirectory),
		prometheus.NewRegistry(),
	)

	if err == nil || !strings.Contains(err.Error(), `source "ya"`) {
		t.Errorf("RunService = %v, want the source named", err)
	}
	if err := listeners.Close(); err == nil {
		t.Error("the page listener is still open")
	}
}

const (
	pluginDirectory      = "../../../plugins/searchpage/.modules"
	pluginCacheDirectory = "../../../plugins/searchpage/.plugin-cache"
)

func runService(
	t *testing.T,
	cfg searchpage.ServiceConfig,
	registry *prometheus.Registry,
) string {
	t.Helper()
	cfg.PluginDirectory = pluginDirectory
	cfg.PluginCacheDirectory = pluginCacheDirectory
	listeners := searchpage.Listeners{Page: listenerFor(t)}
	ctx, cancel := context.WithCancel(context.Background())
	serviceDone := make(chan error, 1)
	go func() {
		serviceDone <- searchpage.RunService(ctx, cfg, listeners, (&net.Dialer{}).DialContext, embed.FS{}, registry)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-serviceDone:
			if err != nil {
				t.Errorf("RunService: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Error("RunService did not stop after context cancel")
		}
	})
	return "http://" + listeners.Page.Addr().String()
}

func TestAResultThatBothSourcesRankLowShowsOnTheFirstPageAndNoResultRepeats(t *testing.T) {
	const sharedAddress = "https://shared.example/"
	corpusText := corpusTextRanking(t, addressesWith(sharedAddress, 8, "crawled"))
	yacySearch := yacySearchRanking(t, addressesWith(sharedAddress, 15, "network"))
	pageURL := runService(t, searchpage.ServiceConfig{
		Sources:            sourcesAt(t, corpusText.URL, yacySearch.URL),
		Ordering:           defaultOrdering,
		ResultListLifetime: time.Minute,
	}, prometheus.NewRegistry())

	firstPage := resultAddressesIn(bodyAt(t, pageURL+"/search?q=page"))
	secondPage := resultAddressesIn(bodyAt(t, pageURL+"/search?q=page&page=2"))

	if !slices.Contains(firstPage, sharedAddress) {
		t.Errorf("first page = %v, want the result that both sources hold", firstPage)
	}
	if len(secondPage) == 0 {
		t.Error("second page is empty, want the results past the first page")
	}
	for _, address := range secondPage {
		if slices.Contains(firstPage, address) {
			t.Errorf("address %s shows on both pages", address)
		}
	}
}

func TestListenersForListensOnThePageAddress(t *testing.T) {
	listeners, err := searchpage.ListenersFor(
		t.Context(), searchpage.ServiceConfig{ListenAddr: "127.0.0.1:0"},
	)
	if err != nil {
		t.Fatalf("ListenersFor: %v", err)
	}
	t.Cleanup(func() { _ = listeners.Page.Close() })
	if listeners.Page.Addr().String() == "127.0.0.1:0" {
		t.Errorf("page listener = %s, want a bound port", listeners.Page.Addr())
	}
}

func TestListenersForFailsOnAnUnusableAddress(t *testing.T) {
	if _, err := searchpage.ListenersFor(
		t.Context(), searchpage.ServiceConfig{ListenAddr: "not-an-address"},
	); err == nil {
		t.Fatal("expected error for an unusable page address")
	}
}

func TestListenersCloseReleasesThePageAddress(t *testing.T) {
	listeners, err := searchpage.ListenersFor(
		t.Context(), searchpage.ServiceConfig{ListenAddr: "127.0.0.1:0"},
	)
	if err != nil {
		t.Fatalf("ListenersFor: %v", err)
	}

	if err := listeners.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := listeners.Close(); err == nil {
		t.Error("second Close = nil, want the closed listener refused")
	}
	reopened, err := servergroup.Listen(t.Context(), listeners.Page.Addr().String())
	if err != nil {
		t.Fatalf("listen on the closed page address: %v", err)
	}
	_ = reopened.Close()
}

func addressesWith(sharedAddress string, sharedPosition int, source string) []string {
	const amountOfAddresses = 60
	addresses := make([]string, 0, amountOfAddresses)
	for position := 1; position <= amountOfAddresses; position++ {
		if position == sharedPosition {
			addresses = append(addresses, sharedAddress)
			continue
		}
		addresses = append(addresses, fmt.Sprintf("https://%s.example/%d", source, position))
	}
	return addresses
}

func corpusTextRanking(t *testing.T, addresses []string) *httptest.Server {
	t.Helper()
	return serverRanking(t, addresses, "limit", func(ranked []map[string]string) any {
		return map[string]any{"matches": ranked}
	})
}

func yacySearchRanking(t *testing.T, addresses []string) *httptest.Server {
	t.Helper()
	return serverRanking(t, addresses, "maximumRecords", func(ranked []map[string]string) any {
		return map[string]any{"channels": []any{map[string]any{"items": ranked}}}
	})
}

func serverRanking(
	t *testing.T,
	addresses []string,
	limitParam string,
	answerWith func(ranked []map[string]string) any,
) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit, err := strconv.Atoi(r.URL.Query().Get(limitParam))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var ranked []map[string]string
		for _, address := range addresses[:min(limit, len(addresses))] {
			ranked = append(ranked, map[string]string{"url": address, "link": address})
		}
		_ = json.NewEncoder(w).Encode(answerWith(ranked))
	}))
	t.Cleanup(server.Close)
	return server
}

func resultAddressesIn(page string) []string {
	links := regexp.MustCompile(`<h2><a href="([^"]+)"`).FindAllStringSubmatch(page, -1)
	addresses := make([]string, 0, len(links))
	for _, link := range links {
		addresses = append(addresses, link[1])
	}
	return addresses
}

func serverAnswering(t *testing.T, answer string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(server.Close)
	return server
}

func sourcesAt(t *testing.T, corpusTextURL, yacySearchURL string) []sourceentries.SourceEntry {
	t.Helper()
	list := strings.NewReplacer(
		"http://corpustext:8096", corpusTextURL, "http://yacydhtsearch:8080", yacySearchURL,
	).Replace(bothSources)
	if corpusTextURL == "" {
		_, list, _ = strings.Cut(list, "},")
		list = "[" + list
	}
	sources, err := sourceentries.EntriesFrom("", list)
	if err != nil {
		t.Fatalf("read the sources: %v", err)
	}
	return sources
}

func urlOf(t *testing.T, raw string) *url.URL {
	t.Helper()
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse %q: %v", raw, err)
	}
	return parsed
}

func hasMetricFamily(t *testing.T, registry *prometheus.Registry, name string) bool {
	t.Helper()
	families, err := registry.Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	for _, family := range families {
		if family.GetName() == name {
			return true
		}
	}
	return false
}

func listenerFor(t *testing.T) net.Listener {
	t.Helper()
	listener, err := servergroup.Listen(t.Context(), "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return listener
}

func bodyAt(t *testing.T, pageURL string) string {
	t.Helper()
	answer := answerTo(t, http.DefaultClient, pageURL)
	defer func() { _ = answer.Body.Close() }()
	body, err := io.ReadAll(answer.Body)
	if err != nil {
		t.Fatalf("read %s: %v", pageURL, err)
	}
	if answer.StatusCode != http.StatusOK {
		t.Fatalf("GET %s answered %d", pageURL, answer.StatusCode)
	}
	return string(body)
}

func statusOf(t *testing.T, target string) int {
	t.Helper()
	answer := answerTo(t, http.DefaultClient, target)
	defer func() { _ = answer.Body.Close() }()
	return answer.StatusCode
}

func redirectOf(t *testing.T, visitURL string) string {
	t.Helper()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	answer := answerTo(t, client, visitURL)
	defer func() { _ = answer.Body.Close() }()
	return answer.Header.Get("Location")
}

func answerTo(t *testing.T, client *http.Client, target string) *http.Response {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	answer, err := client.Do(request)
	if err != nil {
		t.Fatalf("GET %s: %v", target, err)
	}
	return answer
}
