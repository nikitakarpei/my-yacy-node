//go:build e2e

package e2e

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/e2eharness/corpustextservice"
)

const indexedLanguage = "en"

func assertCorpusTextFinds(
	t *testing.T,
	ctx context.Context,
	corpusText corpustextservice.CorpusText,
	originURL string,
) {
	t.Helper()
	match := corpusText.FirstMatchFor(t, ctx, stemmedTerm, indexedLanguage)
	if match.Title != originTitle {
		t.Errorf("matched title = %q, want %q", match.Title, originTitle)
	}
	if !strings.Contains(match.Snippet, stemmedTerm) {
		t.Errorf("matched snippet = %q, want it to carry %q", match.Snippet, stemmedTerm)
	}
	if !strings.Contains(match.URL, strings.TrimSuffix(originURL, "/")) {
		t.Errorf("matched url = %q, want it to carry %q", match.URL, originURL)
	}
	origin, err := url.Parse(originURL)
	if err != nil {
		t.Fatalf("parse origin url: %v", err)
	}
	if matches := corpusText.MatchesOfSite(
		t,
		ctx,
		stemmedTerm,
		origin.Hostname(),
	); len(
		matches,
	) == 0 {
		t.Errorf("no match of the site %q", origin.Hostname())
	}
	if matches := corpusText.MatchesOfSite(
		t,
		ctx,
		stemmedTerm,
		"absent.example",
	); len(
		matches,
	) != 0 {
		t.Errorf("matches of a site without pages = %v", matches)
	}
}
