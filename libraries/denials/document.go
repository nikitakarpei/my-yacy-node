package denials

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	ErrMalformedDocument = errors.New("the denials are malformed")
	servicePattern       = regexp.MustCompile("^[a-z]+$")
	earliestDeniedFrom   = time.Unix(1, 0)
)

type Document struct {
	Schema                string                  `json:"$schema,omitempty"`
	DeniedAppReleases     []DeniedAppRelease      `json:"deniedAppReleases"`
	DeniedServicePrograms []DeniedServicePrograms `json:"deniedServicePrograms"`
}

type DeniedAppRelease struct {
	DeniedFrom         time.Time `json:"deniedFrom"`
	SigningCertificate string    `json:"signingCertificate"`
}

type DeniedServicePrograms struct {
	BuiltFrom   time.Time `json:"builtFrom,omitzero"`
	BuiltBefore time.Time `json:"builtBefore,omitzero"`
	Service     string    `json:"service"`
}

func DocumentFrom(content []byte) (Document, error) {
	var document Document
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&document); err != nil {
		return Document{}, fmt.Errorf("%w: %w", ErrMalformedDocument, err)
	}
	if document.DeniedAppReleases == nil || document.DeniedServicePrograms == nil {
		return Document{}, fmt.Errorf("%w: a list is missing", ErrMalformedDocument)
	}
	for i, release := range document.DeniedAppReleases {
		release.SigningCertificate = plainDigestFrom(release.SigningCertificate)
		if !release.isWellFormed() {
			return Document{}, fmt.Errorf("%w: %+v", ErrMalformedDocument, release)
		}
		document.DeniedAppReleases[i] = release
	}
	for _, programs := range document.DeniedServicePrograms {
		if !programs.areWellFormed() {
			return Document{}, fmt.Errorf("%w: %+v", ErrMalformedDocument, programs)
		}
	}

	return document, nil
}

func plainDigestFrom(writtenDigest string) string {
	return strings.ToLower(strings.ReplaceAll(writtenDigest, ":", ""))
}

func (r DeniedAppRelease) isWellFormed() bool {
	digest, err := hex.DecodeString(r.SigningCertificate)

	return err == nil && len(digest) == sha256.Size && !r.DeniedFrom.Before(earliestDeniedFrom)
}

func (p DeniedServicePrograms) areWellFormed() bool {
	bounded := !p.BuiltFrom.IsZero() || !p.BuiltBefore.IsZero()
	ordered := p.BuiltBefore.IsZero() || p.BuiltFrom.Before(p.BuiltBefore)

	return servicePattern.MatchString(p.Service) && bounded && ordered
}

func (p DeniedServicePrograms) include(builtAt time.Time) bool {
	return !builtAt.Before(p.BuiltFrom) &&
		(p.BuiltBefore.IsZero() || builtAt.Before(p.BuiltBefore))
}
