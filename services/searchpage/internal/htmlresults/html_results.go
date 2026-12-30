// Package htmlresults serves the results of a search to people as an HTML page that the server
// renders: the search box, the operators of the offered sources, and one page of the results in
// groups of one host, with a notice for each source that did not give all its results. Without a query, the page has
// only the search box and the operators. The package also serves the stylesheet of the page.
package htmlresults

import (
	"bytes"
	"context"
	"embed"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/hostgroups"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/opensearchdescription"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchaddress"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
	"github.com/nikitakarpei/yacy-rwi-node/webuistyle"
)

//go:embed templates
var templateFiles embed.FS

const (
	minimumHighlightedWordLength = 2
	firstPageNumber              = 1
)

type ResultLists interface {
	ListFor(ctx context.Context, search searchqueries.Search) searchresults.ResultList
}

type ResultLinks interface {
	LinkFor(page string) string
}

type PageObserver interface {
	PageRenderFailed(ctx context.Context, err error)
}

type htmlResults struct {
	resultLinks    ResultLinks
	observer       PageObserver
	tabBar         template.HTML
	template       *template.Template
	resultLists    ResultLists
	offeredSources []searchqueries.OfferedSource
}

type pageView struct {
	Query                 string
	OpenSearchDescription string
	WebUIStylesheet       string
	Stylesheet            string
	TabBar                template.HTML
	PreviousPage          string
	NextPage              string
	Operators             []operatorView
	Notices               []string
	HostGroups            []hostGroupView
	PageNumber            int
	Searched              bool
}

type operatorView struct {
	Shortcut        string
	LimitingMeaning string
	AddingMeaning   string
}

type hostGroupView struct {
	Host            string
	MoreResultsLink string
	BestResult      resultView
	OtherResults    []resultView
}

type resultView struct {
	Title    string
	Link     string
	ShownURL string
	Snippet  template.HTML
}

func New(
	offeredSources []searchqueries.OfferedSource,
	resultLists ResultLists,
	resultLinks ResultLinks,
	tabBar webuistyle.TabBar,
	observer PageObserver,
) http.Handler {
	return htmlResults{
		resultLists: resultLists,
		resultLinks: resultLinks,
		observer:    observer,
		tabBar:      tabBar.HTML(),
		template: template.Must(
			template.New("page.html").ParseFS(templateFiles, "templates/page.html"),
		),
		offeredSources: offeredSources,
	}
}

func (h htmlResults) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get(searchaddress.QueryParam))
	search := searchqueries.SearchFrom(
		query,
		r.URL.Query().Get(searchaddress.PageNumberParam),
		h.offeredSources,
	)
	h.render(w, r, h.viewFor(r.Context(), query, search))
}

func (h htmlResults) viewFor(
	ctx context.Context,
	query string,
	search searchqueries.Search,
) pageView {
	view := pageView{
		Query:                 query,
		OpenSearchDescription: opensearchdescription.Path,
		WebUIStylesheet:       webuistyle.StylesheetPath,
		Stylesheet:            StylesheetPath,
		TabBar:                h.tabBar,
		Operators:             operatorViewsOf(h.offeredSources),
	}
	if !search.HasWords() {
		return view
	}
	resultList := h.resultLists.ListFor(ctx, search)
	page := searchresults.PageAt(search.PageNumber, hostGroupsFor(search, resultList.Results))
	view.Searched = true
	view.PageNumber = search.PageNumber
	view.Notices = noticesFor(h.offeredSources, resultList)
	view.HostGroups = h.hostGroupViewsOf(page.Entries, query, wordPatternOf(search.Words))
	view.PreviousPage, view.NextPage = pageLinksFor(query, search, page.HasNextPage)
	return view
}

func operatorViewsOf(offeredSources []searchqueries.OfferedSource) []operatorView {
	views := make([]operatorView, 0, len(offeredSources))
	for _, source := range offeredSources {
		views = append(views, operatorView{
			Shortcut:        source.Shortcut,
			LimitingMeaning: limitingMeaningOf(source),
			AddingMeaning:   addingMeaningOf(source),
		})
	}
	return views
}

func hostGroupsFor(
	search searchqueries.Search,
	results []searchresults.MergedResult,
) []hostgroups.HostGroup {
	if search.HasSite() {
		return hostgroups.GroupsPerResultFrom(results)
	}
	return hostgroups.GroupsPerHostFrom(results)
}

func wordPatternOf(words []string) *regexp.Regexp {
	var quotedWords []string
	for _, word := range words {
		if utf8.RuneCountInString(word) >= minimumHighlightedWordLength {
			quotedWords = append(quotedWords, regexp.QuoteMeta(word))
		}
	}
	if len(quotedWords) == 0 {
		return nil
	}
	slices.SortFunc(quotedWords, func(first, second string) int {
		return len(second) - len(first)
	})
	return regexp.MustCompile("(?i)" + strings.Join(quotedWords, "|"))
}

func (h htmlResults) hostGroupViewsOf(
	groups []hostgroups.HostGroup,
	query string,
	wordPattern *regexp.Regexp,
) []hostGroupView {
	views := make([]hostGroupView, 0, len(groups))
	for _, group := range groups {
		resultViews := h.resultViewsOf(group.Results, wordPattern)
		views = append(views, hostGroupView{
			Host:            group.Host,
			MoreResultsLink: moreResultsLinkFor(query, group),
			BestResult:      resultViews[0],
			OtherResults:    resultViews[1:],
		})
	}
	return views
}

func (h htmlResults) resultViewsOf(
	results []searchresults.MergedResult,
	wordPattern *regexp.Regexp,
) []resultView {
	views := make([]resultView, 0, len(results))
	for _, result := range results {
		views = append(views, resultView{
			Title:    result.Title,
			Link:     h.resultLinks.LinkFor(result.URL),
			ShownURL: shownURLOf(result.URL),
			Snippet:  highlightedIn(result.Snippet, wordPattern),
		})
	}
	return views
}

func shownURLOf(resultURL string) string {
	shown := resultURL
	for _, prefix := range []string{"https://", "http://", "www."} {
		shown = strings.TrimPrefix(shown, prefix)
	}
	return strings.TrimSuffix(shown, "/")
}

func highlightedIn(text string, wordPattern *regexp.Regexp) template.HTML {
	var html strings.Builder
	end := 0
	if wordPattern != nil {
		for _, match := range wordPattern.FindAllStringIndex(text, -1) {
			html.WriteString(template.HTMLEscapeString(text[end:match[0]]))
			html.WriteString("<b>" + template.HTMLEscapeString(text[match[0]:match[1]]) + "</b>")
			end = match[1]
		}
	}
	html.WriteString(template.HTMLEscapeString(text[end:]))
	return template.HTML(html.String()) //nolint:gosec // G203: every part of the text is escaped.
}

func moreResultsLinkFor(query string, group hostgroups.HostGroup) string {
	if !group.HasMoreResults {
		return ""
	}
	return pageLinkFor(searchqueries.QueryForHost(query, group.Host), firstPageNumber)
}

func pageLinksFor(
	query string,
	search searchqueries.Search,
	hasNextPage bool,
) (previousPage string, nextPage string) {
	if !search.IsFirstPage() {
		previousPage = pageLinkFor(query, search.PageNumber-1)
	}
	if hasNextPage {
		nextPage = pageLinkFor(query, search.PageNumber+1)
	}
	return previousPage, nextPage
}

func pageLinkFor(query string, pageNumber int) string {
	form := url.Values{searchaddress.QueryParam: {query}}
	if pageNumber > firstPageNumber {
		form.Set(searchaddress.PageNumberParam, strconv.Itoa(pageNumber))
	}
	return searchaddress.Path + "?" + form.Encode()
}

func (h htmlResults) render(w http.ResponseWriter, r *http.Request, view pageView) {
	var page bytes.Buffer
	if err := h.template.Execute(&page, view); err != nil {
		h.observer.PageRenderFailed(r.Context(), err)
		http.Error(
			w,
			http.StatusText(http.StatusInternalServerError),
			http.StatusInternalServerError,
		)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = page.WriteTo(w)
}
