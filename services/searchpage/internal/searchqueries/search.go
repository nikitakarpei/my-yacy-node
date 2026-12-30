// Package searchqueries reads a search from the query that a person types and the page that they
// ask for. Operators in the query choose among the offered sources, the language and the site of
// the search; every other word is a query word. A query without a limiting source operator
// searches every offered source that is not explicit, and the sources that it adds.
package searchqueries

import (
	"strconv"
	"strings"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pagesite"
)

type OfferedSource struct {
	Shortcut string
	Name     string
	Explicit bool
}

func SourceNameOf(
	shortcut string,
	offeredSources []OfferedSource,
) string {
	for _, source := range offeredSources {
		if source.Shortcut == shortcut {
			return source.Name
		}
	}
	return shortcut
}

const (
	limitingOperator = "!"
	addingOperator   = "+!"
	languageOperator = ":"
	siteOperator     = "site:"
	languageLength   = 2
	firstPageNumber  = 1

	languageTagSeparator = "-"
)

type Search struct {
	Site       pagesite.Site
	Language   string
	Words      []string
	Shortcuts  []string
	PageNumber int
}

func SearchFrom(query string, pageNumber string, offeredSources []OfferedSource) Search {
	search := Search{PageNumber: pageNumberFrom(pageNumber)}
	limitingShortcuts, addedShortcuts := map[string]bool{}, map[string]bool{}
	for _, word := range strings.Fields(query) {
		if shortcut, found := shortcutAfter(limitingOperator, word, offeredSources); found {
			limitingShortcuts[shortcut] = true
			continue
		}
		if shortcut, found := shortcutAfter(addingOperator, word, offeredSources); found {
			addedShortcuts[shortcut] = true
			continue
		}
		if language, isOperator := languageOf(word); isOperator {
			search.Language = language
			continue
		}
		if site, isOperator := siteOf(word); isOperator {
			search.Site = site
			continue
		}
		search.Words = append(search.Words, word)
	}
	search.Shortcuts = shortcutsFrom(limitingShortcuts, addedShortcuts, offeredSources)
	return search
}

func pageNumberFrom(pageNumber string) int {
	number, err := strconv.Atoi(pageNumber)
	if err != nil || number < firstPageNumber {
		return firstPageNumber
	}
	return number
}

func shortcutAfter(
	operator string,
	word string,
	offeredSources []OfferedSource,
) (string, bool) {
	operand, isOperator := strings.CutPrefix(word, operator)
	if !isOperator {
		return "", false
	}
	for _, offeredSource := range offeredSources {
		if offeredSource.Shortcut == operand {
			return offeredSource.Shortcut, true
		}
	}
	return "", false
}

func languageOf(word string) (string, bool) {
	code, isOperator := strings.CutPrefix(word, languageOperator)
	if !isOperator {
		return "", false
	}
	return languageFrom(code)
}

func languageFrom(code string) (string, bool) {
	if len(code) != languageLength {
		return "", false
	}
	code = strings.ToLower(code)
	for _, letter := range code {
		if letter < 'a' || letter > 'z' {
			return "", false
		}
	}
	return code, true
}

func siteOf(word string) (pagesite.Site, bool) {
	name, isOperator := strings.CutPrefix(word, siteOperator)
	if !isOperator {
		return pagesite.Site{}, false
	}
	return pagesite.SiteNamed(name)
}

func shortcutsFrom(
	limitingShortcuts map[string]bool,
	addedShortcuts map[string]bool,
	offeredSources []OfferedSource,
) []string {
	var shortcuts []string
	for _, offeredSource := range offeredSources {
		if limitingShortcuts[offeredSource.Shortcut] || addedShortcuts[offeredSource.Shortcut] ||
			(len(limitingShortcuts) == 0 && !offeredSource.Explicit) {
			shortcuts = append(shortcuts, offeredSource.Shortcut)
		}
	}
	return shortcuts
}

func QueryForHost(query string, host string) string {
	return query + " " + siteOperator + host
}

func (s Search) WithDefaultLanguage(languageTag string) Search {
	if s.Language == "" {
		code, _, _ := strings.Cut(languageTag, languageTagSeparator)
		s.Language, _ = languageFrom(code)
	}
	return s
}

func (s Search) HasSite() bool {
	return s.Site != pagesite.Site{}
}

func (s Search) HasWords() bool {
	return len(s.Words) > 0
}

func (s Search) Text() string {
	return strings.Join(s.Words, " ")
}

func (s Search) IsFirstPage() bool {
	return s.PageNumber == firstPageNumber
}
