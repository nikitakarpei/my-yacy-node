// Package jsonresults serves one page of the results of a search to programs as a JSON document.
// The document names each source that did not give all its results.
package jsonresults

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchaddress"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcenotices"
)

const (
	documentContentType = "application/json"
	noQueryError        = "No query"
)

type ResultLists interface {
	ListFor(ctx context.Context, search searchqueries.Search) searchresults.ResultList
}

type jsonResults struct {
	resultLists    ResultLists
	offeredSources []searchqueries.OfferedSource
}

func New(offeredSources []searchqueries.OfferedSource, resultLists ResultLists) http.Handler {
	return jsonResults{resultLists: resultLists, offeredSources: offeredSources}
}

type resultsWireForm struct {
	Query               string           `json:"query"`
	Results             []resultWireForm `json:"results"`
	Answers             []string         `json:"answers"`
	Corrections         []string         `json:"corrections"`
	Infoboxes           []string         `json:"infoboxes"`
	Suggestions         []string         `json:"suggestions"`
	UnresponsiveEngines [][2]string      `json:"unresponsive_engines"`
}

type resultWireForm struct {
	URL           string   `json:"url"`
	Title         string   `json:"title"`
	Content       string   `json:"content"`
	PublishedDate string   `json:"publishedDate,omitempty"`
	Engine        string   `json:"engine"`
	Engines       []string `json:"engines"`
	Positions     []int    `json:"positions"`
}

type errorWireForm struct {
	Error string `json:"error"`
}

func (j jsonResults) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	form := r.URL.Query()
	search := searchqueries.SearchFrom(
		form.Get(searchaddress.QueryParam),
		form.Get(searchaddress.PageNumberParam),
		j.offeredSources,
	).WithDefaultLanguage(form.Get(searchaddress.LanguageParam))
	switch {
	case !search.HasWords():
		writeDocument(w, http.StatusBadRequest, errorWireForm{Error: noQueryError})
	case len(search.Shortcuts) == 0:
		writeDocument(
			w,
			http.StatusBadRequest,
			errorWireForm{Error: sourcenotices.NoChosenSourceText},
		)
	default:
		resultList := j.resultLists.ListFor(r.Context(), search)
		writeDocument(w, http.StatusOK, j.wireFormOf(resultList, search))
	}
}

func writeDocument(w http.ResponseWriter, status int, document any) {
	w.Header().Set("Content-Type", documentContentType)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(document)
}

func (j jsonResults) wireFormOf(
	resultList searchresults.ResultList,
	search searchqueries.Search,
) resultsWireForm {
	return resultsWireForm{
		Query:               search.Text(),
		Results:             j.resultWireFormsOf(resultList.PageAt(search.PageNumber).Results),
		Answers:             []string{},
		Corrections:         []string{},
		Infoboxes:           []string{},
		Suggestions:         []string{},
		UnresponsiveEngines: j.unresponsiveEnginesIn(resultList.SourceReports),
	}
}

func (j jsonResults) resultWireFormsOf(
	results []searchresults.MergedResult,
) []resultWireForm {
	wireForms := make([]resultWireForm, 0, len(results))
	for _, result := range results {
		wireForm := resultWireForm{
			URL:           result.URL,
			Title:         result.Title,
			Content:       result.Snippet,
			PublishedDate: result.PublicationDate(),
		}
		for _, placement := range result.Placements {
			wireForm.Engines = append(
				wireForm.Engines, searchqueries.SourceNameOf(placement.Source, j.offeredSources),
			)
			wireForm.Positions = append(wireForm.Positions, placement.Position)
		}
		wireForm.Engine = wireForm.Engines[0]
		wireForms = append(wireForms, wireForm)
	}
	return wireForms
}

func (j jsonResults) unresponsiveEnginesIn(
	reports []searchresults.SourceReport,
) [][2]string {
	notices := sourcenotices.NoticesFor(reports, j.offeredSources)
	engines := make([][2]string, 0, len(notices))
	for _, notice := range notices {
		engines = append(engines, [2]string{notice.SourceName, notice.Text})
	}
	return engines
}
