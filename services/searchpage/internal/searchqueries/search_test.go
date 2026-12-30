package searchqueries_test

import (
	"slices"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
)

var (
	offeredSources = []searchqueries.OfferedSource{{Shortcut: "ct"}, {Shortcut: "ya"}}
	everyShortcut  = []string{"ct", "ya"}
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

	if !slices.Equal(search.Shortcuts, []string{"ya"}) {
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
		search.Shortcuts, []string{"ya"},
	) {
		t.Errorf("sources = %v, want only the source that is not explicit", search.Shortcuts)
	}
	if search := searchqueries.SearchFrom("!br yacy", "", offeredSources); !slices.Equal(
		search.Shortcuts, []string{"br"},
	) {
		t.Errorf("sources = %v, want the explicit source", search.Shortcuts)
	}
	if search := searchqueries.SearchFrom("yacy", "", offeredSources[1:]); len(
		search.Shortcuts,
	) != 0 {
		t.Errorf("sources = %v, want none", search.Shortcuts)
	}
}

func TestAnAddingOperatorAddsItsSourceToTheOtherSourcesOfTheQuery(t *testing.T) {
	offeredSources := []searchqueries.OfferedSource{
		{Shortcut: "ct"},
		{Shortcut: "ya"},
		{Shortcut: "mw", Explicit: true},
	}

	for query, want := range map[string][]string{
		"+!mw yacy":     {"ct", "ya", "mw"},
		"yacy +!ya":     {"ct", "ya"},
		"!ct +!mw yacy": {"ct", "mw"},
	} {
		search := searchqueries.SearchFrom(query, "", offeredSources)

		if !slices.Equal(search.Shortcuts, want) || search.Text() != "yacy" {
			t.Errorf("%q asks %v for %q, want %v", query, search.Shortcuts, search.Text(), want)
		}
	}
	if search := searchqueries.SearchFrom(
		"+!xyz +mw +1", "", offeredSources,
	); search.Text() != "+!xyz +mw +1" {
		t.Errorf("text = %q, want the words that name no source kept", search.Text())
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

func TestASiteOperatorLimitsTheSearchToTheLastNamedSite(t *testing.T) {
	search := searchqueries.SearchFrom("site:other.org yacy site:example.com", "", offeredSources)

	if search.Site.String() != "example.com" || search.Text() != "yacy" {
		t.Errorf("site = %q and text = %q, want yacy at example.com", search.Site, search.Text())
	}
}

func TestAQueryForAHostSearchesOnlyThatHost(t *testing.T) {
	everySite := searchqueries.SearchFrom("!ya yacy", "", offeredSources)
	oneHost := searchqueries.SearchFrom(
		searchqueries.QueryForHost("!ya yacy", "docs.example.com"), "", offeredSources,
	)

	if everySite.HasSite() || !oneHost.HasSite() || oneHost.Site.String() != "docs.example.com" ||
		oneHost.Text() != "yacy" || !slices.Equal(oneHost.Shortcuts, []string{"ya"}) {
		t.Errorf("searches = %+v and %+v, want the second at one host", everySite, oneHost)
	}
}

func TestAWordThatNamesNoSiteStaysAQueryWord(t *testing.T) {
	for _, word := range []string{"site:", "site:example.com/page", "website:example.com"} {
		search := searchqueries.SearchFrom("yacy "+word, "", offeredSources)

		if search.Site.String() != "" || search.Text() != "yacy "+word {
			t.Errorf("%q gave site %q and text %q, want a query word",
				word, search.Site, search.Text())
		}
	}
}

func TestAQueryOfOnlyOperatorsHasNoWords(t *testing.T) {
	if searchqueries.SearchFrom("!ct :de site:example.com", "", offeredSources).HasWords() {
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

func TestTheDefaultLanguageLimitsASearchWithoutALanguageOperator(t *testing.T) {
	for languageTag, language := range map[string]string{
		"de": "de", "de-DE": "de", "": "", "all": "", "auto": "",
	} {
		search := searchqueries.SearchFrom("yacy", "", offeredSources).
			WithDefaultLanguage(languageTag)
		if search.Language != language {
			t.Errorf("language for %q = %q, want %q", languageTag, search.Language, language)
		}
	}
}

func TestALanguageOperatorWinsOverTheDefaultLanguage(t *testing.T) {
	search := searchqueries.SearchFrom("yacy :fr", "", offeredSources).WithDefaultLanguage("de")

	if search.Language != "fr" {
		t.Errorf("language = %q, want the language of the operator", search.Language)
	}
}
