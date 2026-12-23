package boundeddownload_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/serviceprograms/internal/boundeddownload"
)

func TestContentIsDownloadedUpToItsBound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)

			return
		}
		_, _ = w.Write([]byte("content"))
	}))
	t.Cleanup(server.Close)
	for path, test := range map[string]struct {
		maxBytes int64
		reason   error
	}{
		"/exact":   {7, nil},
		"/longer":  {6, boundeddownload.ErrTooLarge},
		"/missing": {100, boundeddownload.ErrUnexpectedStatus},
	} {
		content, err := boundeddownload.ContentAt(
			t.Context(), server.Client(), server.URL+path, test.maxBytes,
		)

		if !errors.Is(err, test.reason) || test.reason == nil && string(content) != "content" {
			t.Errorf("%s: content = %q, %v, want error %v", path, content, err, test.reason)
		}
	}
}

func TestAnUnreachableAddressHasNoContent(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	for _, address := range []string{server.URL, ":"} {
		if _, err := boundeddownload.ContentAt(
			t.Context(), http.DefaultClient, address, 1,
		); err == nil {
			t.Errorf("%s has content", address)
		}
	}
}
