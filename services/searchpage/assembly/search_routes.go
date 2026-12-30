package searchpageassembly

import (
	"net/http"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/htmlresults"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/opensearchdescription"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchaddress"
	"github.com/nikitakarpei/yacy-rwi-node/webuistyle"
)

func mountSearch(mux *http.ServeMux, htmlResults, jsonResults http.Handler) {
	results := resultsInRequestedFormat(htmlResults, jsonResults)
	mux.Handle("GET /{$}", results)
	mux.Handle("GET "+searchaddress.Path, results)
	mux.Handle("GET "+opensearchdescription.Path, opensearchdescription.New())
	mux.Handle("GET "+htmlresults.StylesheetPath, htmlresults.Stylesheet())
	mux.Handle("GET "+webuistyle.StylesheetPath, webuistyle.Stylesheet())
}

func resultsInRequestedFormat(htmlResults, jsonResults http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get(searchaddress.FormatParam) == searchaddress.JSONFormat {
			jsonResults.ServeHTTP(w, r)
			return
		}
		htmlResults.ServeHTTP(w, r)
	})
}
