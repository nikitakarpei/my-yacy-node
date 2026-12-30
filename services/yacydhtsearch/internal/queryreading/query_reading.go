// Package queryreading reads the text and the language a client sent into the
// query the search asks: each word once, the exclusions apart, the stopwords of
// the language left out, the compound words its neighbouring words form, and the
// site that its last site operator names.
package queryreading

import (
	"strings"

	"github.com/nikitakarpei/yacy-rwi-node/pagesite"
	"github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch/internal/searchquery"
	"github.com/nikitakarpei/yacy-rwi-node/yacymodel"
)

const siteOperator = "site:"

func QueryFrom(text string, language yacymodel.Language) searchquery.Query {
	fields, site := fieldsAndSiteOf(text)
	tokens := tokensOf(fields)
	var words, exclusions []string
	for _, token := range tokens {
		if token.excluded {
			exclusions = appendUnseen(exclusions, token.word)
			continue
		}
		words = appendUnseen(words, token.word)
	}
	searchedWords := searchedWordsOf(words, language)

	return searchquery.Query{
		Words:         searchedWords,
		CompoundWords: compoundWordsOf(tokens, searchedWords),
		Exclusions:    exclusions,
		Language:      language,
		Site:          site,
	}
}

func fieldsAndSiteOf(text string) ([]string, pagesite.Site) {
	var fields []string
	var site pagesite.Site
	for _, field := range strings.Fields(text) {
		if namedSite, isOperator := siteOf(field); isOperator {
			site = namedSite
			continue
		}
		fields = append(fields, field)
	}

	return fields, site
}

func siteOf(field string) (pagesite.Site, bool) {
	name, isOperator := strings.CutPrefix(field, siteOperator)
	if !isOperator {
		return pagesite.Site{}, false
	}

	return pagesite.SiteNamed(name)
}

type token struct {
	word     string
	excluded bool
}

func tokensOf(fields []string) []token {
	var tokens []token
	for _, field := range fields {
		excluded := strings.HasPrefix(field, "-")
		for _, word := range yacymodel.WordsIn(field) {
			tokens = append(tokens, token{word: word, excluded: excluded})
		}
	}

	return tokens
}

func appendUnseen(words []string, word string) []string {
	for _, seen := range words {
		if seen == word {
			return words
		}
	}

	return append(words, word)
}
