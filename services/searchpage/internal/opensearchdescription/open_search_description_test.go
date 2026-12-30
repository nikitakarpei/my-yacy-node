package opensearchdescription_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/opensearchdescription"
)

func TestTheDescriptionSearchesTheHostThatServesIt(t *testing.T) {
	assertDescriptionContains(t, http.Header{},
		"<ShortName>search.example:8097</ShortName>",
		`template="http://search.example:8097/search?q={searchTerms}"`,
	)
}

func TestTheDescriptionBehindAnHTTPSProxySearchesOverHTTPS(t *testing.T) {
	assertDescriptionContains(t, http.Header{"X-Forwarded-Proto": {"https"}},
		`template="https://search.example:8097/search?q=`)
}

func assertDescriptionContains(t *testing.T, headers http.Header, wantedTexts ...string) {
	t.Helper()
	request := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		"http://search.example:8097"+opensearchdescription.Path,
		nil,
	)
	request.Header = headers
	answer := httptest.NewRecorder()
	opensearchdescription.New().ServeHTTP(answer, request)
	for _, text := range wantedTexts {
		if !strings.Contains(answer.Body.String(), text) {
			t.Errorf("description lacks %q:\n%s", text, answer.Body.String())
		}
	}
}
