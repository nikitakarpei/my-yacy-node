package jsonresults_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/jsonresults"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
)

type fakeSource struct {
	asked  *[]searchqueries.Search
	report searchresults.SourceReport
}

type fakeResultLists map[string]fakeSource

func (l fakeResultLists) ListFor(
	_ context.Context,
	search searchqueries.Search,
) searchresults.ResultList {
	var list searchresults.ResultList
	for _, shortcut := range search.Shortcuts {
		source := l[shortcut]
		if source.asked != nil {
			*source.asked = append(*source.asked, search)
		}
		source.report.Shortcut = shortcut
		list.SourceReports = append(list.SourceReports, source.report)
	}
	list.Results = searchresults.MergedResultsFrom(list.SourceReports)
	return list
}

func reportOf(results ...searchresults.Result) searchresults.SourceReport {
	return searchresults.SourceReport{Results: results}
}

func jsonResultsWith(crawledPages, yacyNetwork fakeSource) http.Handler {
	return jsonresults.New(
		[]searchqueries.OfferedSource{
			{Shortcut: "ct", Name: "your crawled pages"},
			{Shortcut: "ya", Name: "the YaCy network"},
		},
		fakeResultLists{"ct": crawledPages, "ya": yacyNetwork},
	)
}

func TestTheDocumentGivesTheMergedResultsWithTheirOwnURLs(t *testing.T) {
	handler := jsonResultsWith(
		fakeSource{report: reportOf(
			searchresults.Result{Title: "First", URL: "https://first.example/", Snippet: "one"},
			searchresults.Result{Title: "Both", URL: "https://both.example/", Snippet: "two"},
		)},
		fakeSource{report: reportOf(searchresults.Result{
			URL: "https://both.example/", PublicationDate: "2026-05-05T10:00:00Z",
		})},
	)

	assertDocument(
		t,
		handler,
		"/search?q=yacy+:en",
		http.StatusOK,
		`{"query":"yacy",`+
			`"results":[`+
			`{"url":"https://first.example/","title":"First","content":"one",`+
			`"engine":"your crawled pages","engines":["your crawled pages"],"positions":[1]},`+
			`{"url":"https://both.example/","title":"Both","content":"two",`+
			`"publishedDate":"2026-05-05T10:00:00Z","engine":"the YaCy network",`+
			`"engines":["the YaCy network","your crawled pages"],"positions":[1,2]}],`+
			`"answers":[],"corrections":[],"infoboxes":[],"suggestions":[],`+
			`"unresponsive_engines":[]}`,
	)
}

func TestTheDocumentNamesTheSourcesThatFailed(t *testing.T) {
	handler := jsonResultsWith(fakeSource{}, fakeSource{
		report: searchresults.SourceReport{State: searchresults.SourceFailed},
	})

	assertDocument(t, handler, "/search?q=yacy", http.StatusOK,
		`{"query":"yacy","results":[],`+
			`"answers":[],"corrections":[],"infoboxes":[],"suggestions":[],`+
			`"unresponsive_engines":[["the YaCy network","Failed to search the YaCy network."]]}`)
}

func TestTheDocumentGivesTheRequestedPageInTheRequestedLanguage(t *testing.T) {
	var asked []searchqueries.Search
	ranking := make([]searchresults.Result, 0, searchresults.EntriesPerPage+1)
	for position := range searchresults.EntriesPerPage + 1 {
		ranking = append(ranking, searchresults.Result{
			URL: fmt.Sprintf("https://example.org/%d", position),
		})
	}
	handler := jsonResultsWith(
		fakeSource{asked: &asked, report: reportOf(ranking...)}, fakeSource{},
	)

	assertDocument(t, handler, "/search?q=yacy&pageno=2&language=de-DE", http.StatusOK,
		`{"query":"yacy","results":[{"url":"https://example.org/10","title":"","content":"",`+
			`"engine":"your crawled pages","engines":["your crawled pages"],"positions":[11]}],`+
			`"answers":[],"corrections":[],"infoboxes":[],"suggestions":[],`+
			`"unresponsive_engines":[]}`)
	if len(asked) != 1 || asked[0].Language != "de" {
		t.Errorf("asked %v, want one search for German pages", asked)
	}
}

func TestADocumentWithoutAQueryIsAnError(t *testing.T) {
	handler := jsonResultsWith(fakeSource{}, fakeSource{})

	assertDocument(t, handler, "/search", http.StatusBadRequest,
		`{"error":"No query"}`)
}

func TestADocumentForAQueryThatChoosesNoSourceIsAnError(t *testing.T) {
	handler := jsonresults.New(
		[]searchqueries.OfferedSource{{Shortcut: "br", Name: "Brave", Explicit: true}},
		fakeResultLists{},
	)

	assertDocument(t, handler, "/search?q=yacy", http.StatusBadRequest,
		`{"error":"Every source here needs its shortcut in the query."}`)
}

func assertDocument(
	t *testing.T,
	handler http.Handler,
	target string,
	wantedStatus int,
	wantedDocument string,
) {
	t.Helper()
	answer := httptest.NewRecorder()
	handler.ServeHTTP(
		answer,
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil),
	)
	if answer.Code != wantedStatus {
		t.Errorf("GET %s answered %d, want %d", target, answer.Code, wantedStatus)
	}
	if contentType := answer.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("content type = %q, want JSON", contentType)
	}
	if document := strings.TrimSpace(answer.Body.String()); document != wantedDocument {
		t.Errorf("document = %s\nwant %s", document, wantedDocument)
	}
}
