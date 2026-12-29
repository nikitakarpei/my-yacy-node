// Package searchqueries reads a search from the query that a person types and the page that they
// ask for. Operators in the query choose among the offered sources and the language of the
// search; every other word is a query word. A query without a limiting source operator searches
// every offered source that is not explicit, and the sources that it adds.
package searchqueries

import (
	"strconv"
	"strings"
)

type OfferedSource struct {
	Shortcut string
	Name     string
	Explicit bool
}

const (
	limitingOperator = "!"
	addingOperator   = "+!"
	languageOperator = ":"
	languageLength   = 2
	firstPageNumber  = 1
)

type Search struct {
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
	if !isOperator || len(code) != languageLength {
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

func (s Search) HasWords() bool {
	return len(s.Words) > 0
}

func (s Search) Text() string {
	return strings.Join(s.Words, " ")
}

func (s Search) IsFirstPage() bool {
	return s.PageNumber == firstPageNumber
}
