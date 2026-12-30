// Package searchquery holds the words a query asks for, its compound words, its
// exclusions, its language and its site, the word hashes that address them on the DHT
// ring, and the spelling a held ranking answers to.
package searchquery

import (
	"strings"

	"github.com/nikitakarpei/yacy-rwi-node/pagesite"
	"github.com/nikitakarpei/yacy-rwi-node/yacymodel"
)

type Query struct {
	Words         []string
	CompoundWords []CompoundWord
	Exclusions    []string
	Language      yacymodel.Language
	Site          pagesite.Site
}

func (q Query) String() string {
	spelled := make([]string, 0, len(q.Words)+len(q.CompoundWords)+len(q.Exclusions)+2)
	spelled = append(spelled, q.Words...)
	for _, compound := range q.CompoundWords {
		spelled = append(spelled, strings.Join(compound.Parts, "+"))
	}
	for _, exclusion := range q.Exclusions {
		spelled = append(spelled, "-"+exclusion)
	}
	if !q.Language.IsZero() {
		spelled = append(spelled, "lr:"+q.Language.String())
	}
	if q.HasSite() {
		spelled = append(spelled, "site:"+q.Site.String())
	}

	return strings.Join(spelled, " ")
}

func (q Query) HasSite() bool {
	return q.Site != pagesite.Site{}
}

func (q Query) WordHashes() []yacymodel.Hash {
	return hashesOf(q.Words)
}

func (q Query) HashesOfWordsAndCompoundWords() []yacymodel.Hash {
	return q.HashesOfWordsAndCompoundWordsUpTo(len(q.CompoundWords))
}

func (q Query) HashesOfWordsAndCompoundWordsUpTo(compoundWordsCeiling int) []yacymodel.Hash {
	hashes := q.WordHashes()
	for _, compound := range q.CompoundWords[:min(max(compoundWordsCeiling, 0), len(q.CompoundWords))] {
		hashes = append(hashes, compound.Hash())
	}

	return hashes
}

func (q Query) ExclusionHashes() []yacymodel.Hash {
	return hashesOf(q.Exclusions)
}

func hashesOf(words []string) []yacymodel.Hash {
	hashes := make([]yacymodel.Hash, 0, len(words))
	for _, word := range words {
		hashes = append(hashes, yacymodel.WordHash(word))
	}

	return hashes
}
