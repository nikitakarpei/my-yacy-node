package searchqueries_test

import (
	"slices"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
)

var (
	offeredSources = []searchqueries.OfferedSource{{Shortcut: "ct"}, {Shortcut: "ya"}}
	everyShortcut  = []searchqueries.Shortcut{"ct", "ya"}
)

func TestASearchWithoutOperatorsAsksEverySourceInAllLanguages(t *testing.T) {
	search := searchqueries.SearchFrom("  peer to   peer ", "", offeredSources)

	if search.Text() != "peer to peer" {
		t.Errorf("text = %q, want the query words", search.Text())
	}
	if !slices.Equal(search.Shortcuts, everyShortcut) {
		t.Errorf("sources = %v, want every source", search.Shortcuts)
	}
	if search.Language != "" {
		t.Errorf("language = %q, want all languages", search.Language)
	}
	if !search.IsFirstPage() || search.PageNumber != 1 {
		t.Errorf("page number = %d, want the first page", search.PageNumber)
	}
}

func TestASourceOperatorChoosesItsSourceAndLeavesTheQueryWords(t *testing.T) {
	search := searchqueries.SearchFrom("!ya yacy", "", offeredSources)

	if !slices.Equal(search.Shortcuts, []searchqueries.Shortcut{"ya"}) {
		t.Errorf("sources = %v, want only the YaCy network", search.Shortcuts)
	}
	if search.Text() != "yacy" {
		t.Errorf("text = %q, want the word without the operator", search.Text())
	}
}

func TestTwoSourceOperatorsChooseBothSourcesInTheirOwnOrder(t *testing.T) {
	search := searchqueries.SearchFrom("!ya !ct yacy", "", offeredSources)

	if !slices.Equal(search.Shortcuts, everyShortcut) {
		t.Errorf("sources = %v, want every source in order", search.Shortcuts)
	}
}

func TestAnUnknownSourceOperatorStaysAQueryWord(t *testing.T) {
	search := searchqueries.SearchFrom("!xyz yacy", "", offeredSources)

	if search.Text() != "!xyz yacy" {
		t.Errorf("text = %q, want the unknown operator kept", search.Text())
	}
	if !slices.Equal(search.Shortcuts, everyShortcut) {
		t.Errorf("sources = %v, want every source", search.Shortcuts)
	}
}

func TestAnExplicitSourceIsAskedOnlyThroughItsOperator(t *testing.T) {
	offeredSources := []searchqueries.OfferedSource{
		{Shortcut: "ya"},
		{Shortcut: "br", Explicit: true},
	}

	if search := searchqueries.SearchFrom("yacy", "", offeredSources); !slices.Equal(
		search.Shortcuts, []searchqueries.Shortcut{"ya"},
	) {
		t.Errorf("sources = %v, want only the source that is not explicit", search.Shortcuts)
	}
	if search := searchqueries.SearchFrom("!br yacy", "", offeredSources); !slices.Equal(
		search.Shortcuts, []searchqueries.Shortcut{"br"},
	) {
		t.Errorf("sources = %v, want the explicit source", search.Shortcuts)
	}
	if search := searchqueries.SearchFrom("yacy", "", offeredSources[1:]); len(
		search.Shortcuts,
	) != 0 {
		t.Errorf("sources = %v, want none", search.Shortcuts)
	}
}

func TestALanguageOperatorChoosesTheLanguageInLowerCase(t *testing.T) {
	search := searchqueries.SearchFrom("yacy :DE", "", offeredSources)

	if search.Language != "de" {
		t.Errorf("language = %q, want de", search.Language)
	}
	if search.Text() != "yacy" {
		t.Errorf("text = %q, want the word without the operator", search.Text())
	}
}

func TestAWordThatOnlyLooksLikeALanguageOperatorStaysAQueryWord(t *testing.T) {
	for _, word := range []string{":deu", ":d1", ":"} {
		search := searchqueries.SearchFrom("yacy "+word, "", offeredSources)

		if search.Language != "" || search.Text() != "yacy "+word {
			t.Errorf("%q gave language %q and text %q, want a query word",
				word, search.Language, search.Text())
		}
	}
}

func TestAQueryOfOnlyOperatorsHasNoWords(t *testing.T) {
	if searchqueries.SearchFrom("!ct :de", "", offeredSources).HasWords() {
		t.Error("search has words, want none")
	}
	if !searchqueries.SearchFrom("yacy", "", offeredSources).HasWords() {
		t.Error("search has no words, want one")
	}
}

func TestThePageNumberIsTheAskedPageOrElseTheFirst(t *testing.T) {
	for pageNumber, want := range map[string]int{"3": 3, "0": 1, "-2": 1, "two": 1, "": 1} {
		search := searchqueries.SearchFrom("yacy", pageNumber, offeredSources)

		if search.PageNumber != want {
			t.Errorf("page %q gave page number %d, want %d", pageNumber, search.PageNumber, want)
		}
	}
	if searchqueries.SearchFrom("yacy", "3", offeredSources).IsFirstPage() {
		t.Error("page 3 is the first page, want a later page")
	}
}
