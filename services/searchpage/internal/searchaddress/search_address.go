// Package searchaddress holds the words in the URL of a search. They are the same for each form
// in which the service gives the results.
package searchaddress

const (
	Path = "/search"

	QueryParam      = "q"
	PageNumberParam = "pageno"
	LanguageParam   = "language"
	FormatParam     = "format"

	JSONFormat = "json"
)
