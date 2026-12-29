package denials_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/denials"
)

const (
	signingCertificate = "72e2a1b0c9d8e7f60514233241506f7e8d9cabbac9d8e7f60514233241506f7e"
	document           = `{"$schema":"./denials.schema.json",
		"deniedAppReleases":[
			{"signingCertificate":"` + signingCertificate + `","deniedFrom":"2026-12-02T00:00:00Z"},
			{"signingCertificate":"` + signingCertificate + `","deniedFrom":"2026-12-01T00:00:00Z"},
			{"signingCertificate":"` + signingCertificate + `","deniedFrom":"2026-12-03T00:00:00Z"}],
		"deniedServicePrograms":[
			{"service":"pagerwi","builtFrom":"2026-12-05T00:00:00Z","builtBefore":"2026-12-09T00:00:00Z"},
			{"service":"pagescrape","builtBefore":"2026-12-05T00:00:00Z"},
			{"service":"other","builtFrom":"2026-12-05T00:00:00Z"}]}`
)

var readTime = time.Date(2026, time.December, 23, 12, 0, 0, 0, time.UTC)

type events struct{ unread, cacheUnread, cacheUnwritten error }

func (e *events) DenialsUnread(_ context.Context, cause error)  { e.unread = cause }
func (e *events) CacheUnread(_ context.Context, cause error)    { e.cacheUnread = cause }
func (e *events) CacheUnwritten(_ context.Context, cause error) { e.cacheUnwritten = cause }

type publishedDocument struct {
	server  *httptest.Server
	content string
}

func publish(t *testing.T) *publishedDocument {
	t.Helper()
	published := &publishedDocument{content: document}
	published.server = httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			if published.content == "" {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
			_, _ = w.Write([]byte(published.content))
		},
	))
	t.Cleanup(published.server.Close)

	return published
}

func (d *publishedDocument) open(t *testing.T, cachePath string) (*denials.Denials, *events) {
	t.Helper()
	observed := &events{}

	return denials.Open(
		t.Context(), d.server.Client(), d.server.URL, cachePath, observed,
	), observed
}

func refreshedDenials(t *testing.T) *denials.Denials {
	t.Helper()
	refreshed, _ := publish(t).open(t, filepath.Join(t.TempDir(), "cache.json"))
	refreshed.Refresh(t.Context(), readTime)

	return refreshed
}

func TestBeforeTheirFirstReadNothingIsDenied(t *testing.T) {
	unread, _ := publish(t).open(t, filepath.Join(t.TempDir(), "cache.json"))

	_, denied := unread.AppReleaseDeniedFrom(signingCertificate)

	if denied || unread.DenyServiceProgram("other", readTime) || !unread.ReadAt().IsZero() {
		t.Error("denials that were not read deny something")
	}
}

func TestAnAppReleaseIsDeniedFromItsEarliestTime(t *testing.T) {
	refreshed := refreshedDenials(t)

	from, denied := refreshed.AppReleaseDeniedFrom(signingCertificate)

	if want := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC); !denied ||
		!from.Equal(want) {
		t.Errorf("denied from %v, %v, want %v", from, denied, want)
	}
	if _, denied := refreshed.AppReleaseDeniedFrom("other"); denied {
		t.Error("another app release is denied")
	}
}

func TestAServiceProgramBuiltInADeniedPeriodIsDenied(t *testing.T) {
	refreshed := refreshedDenials(t)
	for _, test := range []struct {
		service, builtAt string
		denied           bool
	}{
		{"pagerwi", "2026-12-04T23:59:59Z", false},
		{"pagerwi", "2026-12-05T00:00:00Z", true},
		{"pagerwi", "2026-12-08T23:59:59Z", true},
		{"pagerwi", "2026-12-09T00:00:00Z", false},
		{"pagescrape", "2020-01-01T00:00:00Z", true},
		{"pagescrape", "2026-12-05T00:00:00Z", false},
		{"other", "2026-12-04T00:00:00Z", false},
		{"other", "2036-12-05T00:00:00Z", true},
		{"unlisted", "2026-12-06T00:00:00Z", false},
	} {
		builtAt, err := time.Parse(time.RFC3339, test.builtAt)
		if err != nil {
			t.Fatal(err)
		}

		if denied := refreshed.DenyServiceProgram(test.service, builtAt); denied != test.denied {
			t.Errorf("%s built at %s: denied = %v", test.service, test.builtAt, denied)
		}
	}
}

func TestTheLastDenialsOutliveARestartAndAnUnreadDocument(t *testing.T) {
	published := publish(t)
	cachePath := filepath.Join(t.TempDir(), "cache.json")
	first, _ := published.open(t, cachePath)
	first.Refresh(t.Context(), readTime)

	for name, content := range map[string]string{"no answer": "", "malformed": "{"} {
		published.content = content
		reopened, observed := published.open(t, cachePath)

		reopened.Refresh(t.Context(), readTime.Add(time.Hour))

		_, denied := reopened.AppReleaseDeniedFrom(signingCertificate)
		if !denied || !reopened.DenyServiceProgram("other", readTime) ||
			!reopened.ReadAt().Equal(readTime) {
			t.Errorf("%s: the last denials are lost", name)
		}
		if observed.unread == nil {
			t.Errorf("%s: the unread document was not reported", name)
		}
	}
}

func TestAnUnusableCacheIsReported(t *testing.T) {
	directory := t.TempDir()
	malformed := filepath.Join(directory, "malformed.json")
	if err := os.WriteFile(malformed, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, cachePath := range map[string]string{"malformed": malformed, "directory": directory} {
		opened, observed := publish(t).open(t, cachePath)
		if observed.cacheUnread == nil || !opened.ReadAt().IsZero() {
			t.Errorf("%s: the unread cache was not reported", name)
		}
	}
	opened, observed := publish(t).open(t, filepath.Join(directory, "missing", "cache.json"))

	opened.Refresh(t.Context(), readTime)

	if observed.cacheUnwritten == nil || !opened.DenyServiceProgram("other", readTime) {
		t.Error("an unwritten cache was not reported, or lost the denials")
	}
}
