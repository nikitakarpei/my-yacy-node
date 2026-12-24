package trustedappreleases

import (
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"slices"
)

var ErrReusedSigningCertificate = errors.New(
	"the signing certificate of the release is that of another trusted release",
)

type TrustedReleases struct {
	trusted            map[string]TrustedRelease
	cache              *ReleaseCache
	workflow           ReleaseWorkflow
	provenanceVerifier ProvenanceVerifier
	releaseSource      ReleaseSource
	observer           RefreshObserver
}

func New(
	cache *ReleaseCache,
	workflow ReleaseWorkflow,
	provenanceVerifier ProvenanceVerifier,
	releaseSource ReleaseSource,
	observer RefreshObserver,
) *TrustedReleases {
	lastRefresh := cache.LastRefresh()
	trusted := map[string]TrustedRelease{}
	for _, release := range lastRefresh.Releases {
		trusted[release.Tag] = release
	}

	return &TrustedReleases{
		trusted:            trusted,
		cache:              cache,
		workflow:           workflow,
		provenanceVerifier: provenanceVerifier,
		releaseSource:      releaseSource,
		observer:           observer,
	}
}

func (r *TrustedReleases) Refresh(ctx context.Context) {
	r.trustListedReleases(ctx)
	r.cache.Write(ctx, r.cachedRefresh())
	r.observer.Refreshed(ctx, len(r.trusted))
}

func (r *TrustedReleases) trustListedReleases(ctx context.Context) {
	tags, err := r.releaseSource.TagsOldestFirst(ctx)
	if err != nil {
		r.observer.ReleasesUnlisted(ctx, err)

		return
	}
	for _, tag := range r.untrustedTagsFrom(tags) {
		r.trust(ctx, tag)
	}
}

func (r *TrustedReleases) untrustedTagsFrom(tags []string) []string {
	return slices.DeleteFunc(slices.Clone(tags), func(tag string) bool {
		_, trusted := r.trusted[tag]

		return trusted || !r.workflow.Covers(tag)
	})
}

func (r *TrustedReleases) trust(ctx context.Context, tag string) {
	release, err := r.releaseSource.ReleaseOf(ctx, tag)
	if err != nil {
		r.observer.ReleaseUnread(ctx, tag, err)

		return
	}
	verdict := r.verdictOn(release)
	if !verdict.Trusted {
		r.observer.ReleaseUntrusted(ctx, tag, verdict.Reason)

		return
	}
	r.trusted[tag] = verdict.TrustedRelease
}

func (r *TrustedReleases) verdictOn(release Release) Verdict {
	provenance, err := r.provenanceVerifier.ProvenanceOf(
		release.SignedBundle, sha256.Sum256(release.Record),
	)
	if err != nil {
		return untrusted(fmt.Errorf("verify the provenance of the release record: %w", err))
	}
	verdict := r.workflow.VerdictOn(release, provenance)
	if verdict.Trusted && r.trustsSigningCertificate(verdict.TrustedRelease.SigningCertificate) {
		return untrusted(ErrReusedSigningCertificate)
	}

	return verdict
}

func (r *TrustedReleases) trustsSigningCertificate(signingCertificate string) bool {
	for _, release := range r.trusted {
		if release.SigningCertificate == signingCertificate {
			return true
		}
	}

	return false
}

func (r *TrustedReleases) cachedRefresh() CachedRefresh {
	return CachedRefresh{Releases: r.Releases()}
}

func (r *TrustedReleases) Releases() []TrustedRelease {
	return slices.SortedFunc(maps.Values(r.trusted), byTag)
}

func byTag(a, b TrustedRelease) int {
	return cmp.Compare(a.Tag, b.Tag)
}
