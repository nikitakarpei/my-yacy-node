// Package searchqueries reads a search from the query that a person types and the page that they
// ask for. Operators in the query choose among the offered sources and the language of the
// search; every other word is a query word. A query without a source operator searches every offered
// source that is not explicit.
package searchqueries

import (
	"strconv"
	"strings"
)

type Shortcut string

type OfferedSource struct {
	Shortcut Shortcut
	Explicit bool
}

const (
	sourceOperator   = "!"
	languageOperator = ":"
	languageLength   = 2
	firstPageNumber  = 1
)

type Search struct {
	Language   string
	Words      []string
	Shortcuts  []Shortcut
	PageNumber int
}

func SearchFrom(query string, pageNumber string, offeredSources []OfferedSource) Search {
	search := Search{PageNumber: pageNumberFrom(pageNumber)}
	chosenShortcuts := map[Shortcut]bool{}
	for _, word := range strings.Fields(query) {
		if shortcut, isOperator := shortcutOf(word, offeredSources); isOperator {
			chosenShortcuts[shortcut] = true
			continue
		}
		if language, isOperator := languageOf(word); isOperator {
			search.Language = language
			continue
		}
		search.Words = append(search.Words, word)
	}
	search.Shortcuts = shortcutsFrom(chosenShortcuts, offeredSources)
	return search
}

func pageNumberFrom(pageNumber string) int {
	number, err := strconv.Atoi(pageNumber)
	if err != nil || number < firstPageNumber {
		return firstPageNumber
	}
	return number
}

func shortcutOf(word string, offeredSources []OfferedSource) (Shortcut, bool) {
	operand, isOperator := strings.CutPrefix(word, sourceOperator)
	if !isOperator {
		return "", false
	}
	for _, offeredSource := range offeredSources {
		if string(offeredSource.Shortcut) == operand {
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

func shortcutsFrom(chosenShortcuts map[Shortcut]bool, offeredSources []OfferedSource) []Shortcut {
	var shortcuts []Shortcut
	for _, offeredSource := range offeredSources {
		if chosenShortcuts[offeredSource.Shortcut] ||
			(len(chosenShortcuts) == 0 && !offeredSource.Explicit) {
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
