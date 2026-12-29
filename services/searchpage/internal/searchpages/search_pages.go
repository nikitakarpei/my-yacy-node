// Package searchpages serves the search page as HTML that the server renders: the search box, the
// operators of the offered sources, and one page of the results of a search, with a
// notice for each source that did not give all its results. It also serves the OpenSearch
// description that lets a browser add the page as a search engine.
package searchpages

import (
	"context"
	"embed"
	"net/http"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
	"github.com/nikitakarpei/yacy-rwi-node/webuistyle"
)

//go:embed static
var staticFiles embed.FS

const (
	searchPath                = "/search"
	openSearchDescriptionPath = "/opensearch.xml"
)

type ResultLists interface {
	ListFor(ctx context.Context, search searchqueries.Search) searchresults.ResultList
}

type OfferedSource struct {
	Shortcut string
	Name     string
	Explicit bool
}

type ResultLinks interface {
	LinkFor(page string) string
}

type PageObserver interface {
	PageRenderFailed(ctx context.Context, err error)
}

func New(
	offeredSources []OfferedSource,
	resultLists ResultLists,
	resultLinks ResultLinks,
	tabBar webuistyle.TabBar,
	observer PageObserver,
) http.Handler {
	page := newResultsPage(offeredSources, resultLists, resultLinks, tabBar, observer)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", page.show)
	mux.HandleFunc("GET "+searchPath, page.show)
	mux.HandleFunc("GET "+openSearchDescriptionPath, showOpenSearchDescription)
	mux.Handle("GET /static/", http.FileServerFS(staticFiles))
	mux.Handle("GET "+webuistyle.StylesheetPath, webuistyle.Stylesheet())
	return mux
}
