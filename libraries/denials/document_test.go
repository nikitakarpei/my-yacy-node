package denials_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/denials"
)

func TestThePublishedDenialsAreReadable(t *testing.T) {
	content, err := os.ReadFile("denials.json")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := denials.DocumentFrom(content); err != nil {
		t.Errorf("the published denials are not readable: %v", err)
	}
}

func TestADigestThatKeytoolWroteIsRead(t *testing.T) {
	pairs := make([]string, 0, len(signingCertificate)/2)
	for i := 0; i < len(signingCertificate); i += 2 {
		pairs = append(pairs, strings.ToUpper(signingCertificate[i:i+2]))
	}

	read, err := denials.DocumentFrom([]byte(documentOf(
		`{"signingCertificate":"`+strings.Join(
			pairs,
			":",
		)+`","deniedFrom":"2026-12-01T00:00:00Z"}`,
		"",
	)))

	if err != nil || len(read.DeniedAppReleases) != 1 ||
		read.DeniedAppReleases[0].SigningCertificate != signingCertificate {
		t.Errorf("document = %+v, %v, want the plain digest", read, err)
	}
}

func documentOf(deniedAppRelease, deniedServicePrograms string) string {
	return `{"deniedAppReleases":[` + deniedAppRelease +
		`],"deniedServicePrograms":[` + deniedServicePrograms + `]}`
}

func TestAMalformedDocumentIsRefused(t *testing.T) {
	for name, content := range map[string]string{
		"not JSON":            "{",
		"no lists":            `{}`,
		"no service programs": `{"deniedAppReleases":[]}`,
		"no app releases":     `{"deniedServicePrograms":[]}`,
		"unknown field":       `{"deniedAppReleases":[],"deniedServicePrograms":[],"other":1}`,
		"short certificate":   documentOf(`{"signingCertificate":"72e2","deniedFrom":"2026-12-01T00:00:00Z"}`, ""),
		"no denied from":      documentOf(`{"signingCertificate":"`+signingCertificate+`"}`, ""),
		"denied from 1970":    documentOf(`{"signingCertificate":"`+signingCertificate+`","deniedFrom":"1970-01-01T00:00:00Z"}`, ""),
		"no service":          documentOf("", `{"builtFrom":"2026-12-01T00:00:00Z"}`),
		"no period":           documentOf("", `{"service":"pagerwi"}`),
		"empty period":        documentOf("", `{"service":"pagerwi","builtFrom":"2026-12-01T00:00:00Z","builtBefore":"2026-12-01T00:00:00Z"}`),
	} {
		if _, err := denials.DocumentFrom([]byte(content)); !errors.Is(
			err, denials.ErrMalformedDocument,
		) {
			t.Errorf("%s: error = %v, want %v", name, err, denials.ErrMalformedDocument)
		}
	}
}
