package github_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/trustedserviceprograms/programsources/github"
)

const (
	listPath = "/repositories/1/releases?per_page=100"
	digest   = "16a2d86cca5fb8a9b842ddb2943437721cd259eef80a560836d3dd10ec7c1b49"
)

func sourceOver(t *testing.T, answers map[string]string) github.Source {
	t.Helper()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answer, found := answers[r.URL.RequestURI()]
		if !found {
			http.NotFound(w, r)

			return
		}
		_, _ = w.Write([]byte(strings.ReplaceAll(answer, "SERVER", server.URL)))
	}))
	t.Cleanup(server.Close)

	return github.New(server.Client(), server.URL, "1", "pagerwi", "arm64")
}

func releaseJSON(tag, publishedAt, digest string) string {
	return fmt.Sprintf(`{"tag_name":%q,"published_at":%q,"assets":[
		{"name":"pagerwi-linux-amd64","digest":"sha256:00","browser_download_url":"SERVER/amd64"},
		{"name":"pagerwi-linux-arm64","digest":%q,"browser_download_url":"SERVER/program"},
		{"name":"pagerwi.sigstore.json","browser_download_url":"SERVER/bundle"}]}`,
		tag, publishedAt, digest)
}

func TestThePublishedProgramsOfTheServiceAreListedNewestFirst(t *testing.T) {
	valid := "sha256:" + digest
	source := sourceOver(t, map[string]string{
		listPath: "[" + strings.Join([]string{
			releaseJSON("pagerwi-111111111111", "2026-12-21T02:00:00Z", valid),
			releaseJSON("pagerwi-222222222222", "2026-12-22T02:00:00Z", valid),
			releaseJSON("pagescrape-333333333333", "2026-12-23T02:00:00Z", valid),
			releaseJSON("pagerwi-444444444444", "2026-12-23T02:00:00Z", "md5:00"),
			releaseJSON("pagerwi-555555555555", "2026-12-23T02:00:00Z", "sha256:00"),
			`{"tag_name":"pagerwi-666666666666","published_at":"2026-12-23T02:00:00Z"}`,
		}, ",") + "]",
		"/program": "program",
		"/bundle":  "bundle",
	})

	programs, err := source.ProgramsNewestFirst(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(programs) != 2 || programs[0].Tag != "pagerwi-222222222222" ||
		programs[1].Tag != "pagerwi-111111111111" {
		t.Fatalf("programs = %+v, want the two complete ones of pagerwi", programs)
	}
	if fmt.Sprintf("%x", programs[0].Digest) != digest {
		t.Errorf("digest = %x, want %s", programs[0].Digest, digest)
	}
	program, programErr := source.ProgramOf(t.Context(), programs[0])
	bundle, bundleErr := source.SignedBundleOf(t.Context(), programs[0])
	if string(program) != "program" || string(bundle) != "bundle" {
		t.Errorf("program = %q, %v, bundle = %q, %v", program, programErr, bundle, bundleErr)
	}
}

func TestAnUnusableReleaseListIsAnError(t *testing.T) {
	for name, answers := range map[string]map[string]string{
		"no answer": {}, "malformed": {listPath: "{"},
	} {
		if _, err := sourceOver(t, answers).ProgramsNewestFirst(t.Context()); err == nil {
			t.Errorf("%s: listed, want an error", name)
		}
	}
}
