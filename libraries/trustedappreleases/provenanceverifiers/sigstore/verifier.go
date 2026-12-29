// Package sigstore verifies the provenance that GitHub Actions attests through Sigstore. A
// bundle verifies when its certificate chains to the trusted root, has a certificate timestamp
// of a log, is in the transparency log, comes from the GitHub Actions token issuer, and its
// statement has the subject. The trusted root is fetched again for each bundle. The provenance is
// the claims of the certificate about the run, and the earliest verified time of the bundle.
package sigstore

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"time"

	"github.com/sigstore/sigstore-go/pkg/bundle"
	"github.com/sigstore/sigstore-go/pkg/root"
	"github.com/sigstore/sigstore-go/pkg/verify"

	"github.com/nikitakarpei/yacy-rwi-node/trustedappreleases"
)

const githubActionsIssuer = "https://token.actions.githubusercontent.com"

type TrustedRootSource interface {
	TrustedRoot() (root.TrustedMaterial, error)
}

type Verifier struct {
	trustedRootSource TrustedRootSource
}

func New(trustedRootSource TrustedRootSource) Verifier {
	return Verifier{trustedRootSource: trustedRootSource}
}

func (v Verifier) ProvenanceOf(
	signedBundle []byte,
	subject [sha256.Size]byte,
) (trustedappreleases.Provenance, error) {
	var parsedBundle bundle.Bundle
	if err := parsedBundle.UnmarshalJSON(signedBundle); err != nil {
		return trustedappreleases.Provenance{}, fmt.Errorf("read the bundle: %w", err)
	}
	result, err := v.verificationOf(&parsedBundle, subject)
	if err != nil {
		return trustedappreleases.Provenance{}, err
	}

	return provenanceFrom(result), nil
}

func (v Verifier) verificationOf(
	parsedBundle *bundle.Bundle,
	subject [sha256.Size]byte,
) (*verify.VerificationResult, error) {
	trustedRoot, err := v.trustedRootSource.TrustedRoot()
	if err != nil {
		return nil, fmt.Errorf("fetch the Sigstore trusted root: %w", err)
	}
	bundleVerifier, err := verify.NewVerifier(trustedRoot,
		verify.WithSignedCertificateTimestamps(1),
		verify.WithTransparencyLog(1),
		verify.WithObserverTimestamps(1),
	)
	if err != nil {
		return nil, fmt.Errorf("make the bundle verifier: %w", err)
	}
	issuerIdentity, err := verify.NewShortCertificateIdentity(githubActionsIssuer, "", "", ".+")
	if err != nil {
		return nil, fmt.Errorf("name the certificate issuer: %w", err)
	}
	result, err := bundleVerifier.Verify(parsedBundle, verify.NewPolicy(
		verify.WithArtifactDigest("sha256", subject[:]),
		verify.WithCertificateIdentity(issuerIdentity),
	))
	if err != nil {
		return nil, fmt.Errorf("verify the bundle: %w", err)
	}

	return result, nil
}

func provenanceFrom(result *verify.VerificationResult) trustedappreleases.Provenance {
	summary := result.Signature.Certificate

	return trustedappreleases.Provenance{
		AttestedAt:        earliestOf(result.VerifiedTimestamps),
		WorkflowAddress:   summary.BuildSignerURI,
		RepositoryAddress: summary.SourceRepositoryURI,
		RepositoryID:      summary.SourceRepositoryIdentifier,
		OwnerID:           summary.SourceRepositoryOwnerIdentifier,
		Ref:               summary.SourceRepositoryRef,
		Commit:            summary.SourceRepositoryDigest,
		Runner:            summary.RunnerEnvironment,
		Visibility:        summary.SourceRepositoryVisibilityAtSigning,
	}
}

func earliestOf(timestamps []verify.TimestampVerificationResult) time.Time {
	return slices.MinFunc(timestamps, func(a, b verify.TimestampVerificationResult) int {
		return a.Timestamp.Compare(b.Timestamp)
	}).Timestamp.UTC()
}
