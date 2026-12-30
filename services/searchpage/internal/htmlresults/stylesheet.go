package htmlresults

import (
	"embed"
	"net/http"
)

const StylesheetPath = "/static/search.css"

//go:embed static
var staticFiles embed.FS

func Stylesheet() http.Handler {
	return http.FileServerFS(staticFiles)
}
