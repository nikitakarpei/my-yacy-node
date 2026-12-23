package withdrawnbuilds_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/serviceprograms/withdrawnbuilds"
)

const (
	commit   = "b6484b2f894d42e692f226f2ec6ba61a003f4922"
	document = `{"$schema":"./withdrawn-builds.schema.json","withdrawnBuilds":[{"service":"pagerwi","commit":"` + commit + `"}]}`
)

var readTime = time.Date(2026, time.December, 23, 12, 0, 0, 0, time.UTC)

type events struct{ unread, cacheUnread, cacheUnwritten error }

func (e *events) WithdrawnBuildsUnread(_ context.Context, cause error) { e.unread = cause }
func (e *events) CacheUnread(_ context.Context, cause error)           { e.cacheUnread = cause }
func (e *events) CacheUnwritten(_ context.Context, cause error)        { e.cacheUnwritten = cause }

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

func (d *publishedDocument) list(
	t *testing.T,
	cachePath string,
) (*withdrawnbuilds.List, *events) {
	t.Helper()
	observed := &events{}

	return withdrawnbuilds.Open(
		t.Context(), d.server.Client(), d.server.URL, cachePath, observed,
	), observed
}

func TestARefreshedListIncludesTheWithdrawnBuilds(t *testing.T) {
	list, _ := publish(t).list(t, filepath.Join(t.TempDir(), "cache.json"))
	if !list.ReadAt().IsZero() || list.Includes("pagerwi", commit) {
		t.Fatal("the list holds builds before it was read")
	}

	list.Refresh(t.Context(), readTime)

	if !list.Includes("pagerwi", commit) || list.Includes("pagescrape", commit) {
		t.Error("the list does not include exactly the withdrawn pagerwi build")
	}
	if !list.ReadAt().Equal(readTime) {
		t.Errorf("read at %v, want %v", list.ReadAt(), readTime)
	}
}

func TestTheLastListOutlivesARestartAndAnUnreadDocument(t *testing.T) {
	published := publish(t)
	cachePath := filepath.Join(t.TempDir(), "cache.json")
	list, _ := published.list(t, cachePath)
	list.Refresh(t.Context(), readTime)

	for name, content := range map[string]string{"no answer": "", "malformed": "{"} {
		published.content = content
		reopened, observed := published.list(t, cachePath)

		reopened.Refresh(t.Context(), readTime.Add(time.Hour))

		if !reopened.Includes("pagerwi", commit) || !reopened.ReadAt().Equal(readTime) {
			t.Errorf("%s: the last list is lost", name)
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
		list, observed := publish(t).list(t, cachePath)
		if observed.cacheUnread == nil || !list.ReadAt().IsZero() {
			t.Errorf("%s: the unread cache was not reported", name)
		}
	}
	list, observed := publish(t).
		list(t, filepath.Join(directory, "missing", "cache.json"))

	list.Refresh(t.Context(), readTime)

	if observed.cacheUnwritten == nil || !list.Includes("pagerwi", commit) {
		t.Error("an unwritten cache was not reported, or lost the list")
	}
}

func TestAMalformedDocumentIsRefused(t *testing.T) {
	for name, content := range map[string]string{
		"no JSON":       "{",
		"no list":       `{}`,
		"unknown field": `{"withdrawnBuilds":[],"other":1}`,
		"no service":    `{"withdrawnBuilds":[{"commit":"` + commit + `"}]}`,
		"short commit":  `{"withdrawnBuilds":[{"service":"pagerwi","commit":"b6484b2f894d"}]}`,
	} {
		if _, err := withdrawnbuilds.BuildsFrom([]byte(content)); !errors.Is(
			err, withdrawnbuilds.ErrMalformedDocument,
		) {
			t.Errorf("%s: error = %v, want %v", name, err, withdrawnbuilds.ErrMalformedDocument)
		}
	}
}
