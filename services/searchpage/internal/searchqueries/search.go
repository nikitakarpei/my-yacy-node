// Package searchqueries reads a search from the query that a person types and the page that they
// ask for. Operators in the query choose among the offered sources and the language of the
// search; every other word is a query word. A query without a source operator searches every offered
// source that is not explicit.
package searchqueries

import (
	"strconv"
	"strings"
)

type Source string

type OfferedSource struct {
	Source   Source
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
	Sources    []Source
	PageNumber int
}

func SearchFrom(query string, pageNumber string, offeredSources []OfferedSource) Search {
	search := Search{PageNumber: pageNumberFrom(pageNumber)}
	chosenSources := map[Source]bool{}
	for _, word := range strings.Fields(query) {
		if source, isOperator := sourceOf(word, offeredSources); isOperator {
			chosenSources[source] = true
			continue
		}
		if language, isOperator := languageOf(word); isOperator {
			search.Language = language
			continue
		}
		search.Words = append(search.Words, word)
	}
	search.Sources = sourcesFrom(chosenSources, offeredSources)
	return search
}

func pageNumberFrom(pageNumber string) int {
	number, err := strconv.Atoi(pageNumber)
	if err != nil || number < firstPageNumber {
		return firstPageNumber
	}
	return number
}

func sourceOf(word string, offeredSources []OfferedSource) (Source, bool) {
	shortcut, isOperator := strings.CutPrefix(word, sourceOperator)
	if !isOperator {
		return "", false
	}
	for _, offeredSource := range offeredSources {
		if string(offeredSource.Source) == shortcut {
			return offeredSource.Source, true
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

func sourcesFrom(chosenSources map[Source]bool, offeredSources []OfferedSource) []Source {
	var sources []Source
	for _, offeredSource := range offeredSources {
		if chosenSources[offeredSource.Source] ||
			(len(chosenSources) == 0 && !offeredSource.Explicit) {
			sources = append(sources, offeredSource.Source)
		}
	}
	return sources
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
