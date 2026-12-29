// Package github finds the released programs of a service in the releases of a repository,
// through one call to the GitHub REST API. The programs and their Sigstore bundles come from
// their download addresses.
package github

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/boundeddownload"
	"github.com/nikitakarpei/yacy-rwi-node/trustedserviceprograms"
)

const (
	maxListBytes    = 8 << 20
	maxBundleBytes  = 1 << 20
	maxProgramBytes = 64 << 20
	digestPrefix    = "sha256:"
)

type Source struct {
	client      *http.Client
	listAddress string
	tagPattern  *regexp.Regexp
	programName string
	bundleName  string
}

type publishedRelease struct {
	PublishedAt time.Time `json:"published_at"`
	TagName     string    `json:"tag_name"`
	Assets      []asset   `json:"assets"`
}

type asset struct {
	Name        string `json:"name"`
	DownloadURL string `json:"browser_download_url"`
	Digest      string `json:"digest"`
}

func New(
	client *http.Client,
	apiAddress, repositoryID, service, architecture string,
) Source {
	return Source{
		client: client,
		listAddress: apiAddress + "/repositories/" + url.PathEscape(repositoryID) +
			"/releases?per_page=100",
		tagPattern:  regexp.MustCompile("^" + regexp.QuoteMeta(service) + "-[0-9a-f]{12}$"),
		programName: service + "-linux-" + architecture,
		bundleName:  service + ".sigstore.json",
	}
}

func (s Source) ProgramsNewestFirst(
	ctx context.Context,
) ([]trustedserviceprograms.PublishedProgram, error) {
	content, err := boundeddownload.ContentAt(ctx, s.client, s.listAddress, maxListBytes)
	if err != nil {
		return nil, err
	}
	var releases []publishedRelease
	if err := json.Unmarshal(content, &releases); err != nil {
		return nil, fmt.Errorf("read the releases at %s: %w", s.listAddress, err)
	}
	slices.SortStableFunc(releases, func(a, b publishedRelease) int {
		return b.PublishedAt.Compare(a.PublishedAt)
	})
	var programs []trustedserviceprograms.PublishedProgram
	for _, release := range releases {
		if program, complete := s.publishedProgramFrom(release); complete {
			programs = append(programs, program)
		}
	}

	return programs, nil
}

func (s Source) publishedProgramFrom(
	release publishedRelease,
) (program trustedserviceprograms.PublishedProgram, complete bool) {
	programAsset, hasProgram := release.assetNamed(s.programName)
	bundle, hasBundle := release.assetNamed(s.bundleName)
	digest, hasDigest := digestFrom(programAsset.Digest)
	if !s.tagPattern.MatchString(release.TagName) || !hasProgram || !hasBundle || !hasDigest {
		return trustedserviceprograms.PublishedProgram{}, false
	}

	return trustedserviceprograms.PublishedProgram{
		Tag:           release.TagName,
		Digest:        digest,
		Address:       programAsset.DownloadURL,
		BundleAddress: bundle.DownloadURL,
	}, true
}

func (r publishedRelease) assetNamed(name string) (named asset, found bool) {
	i := slices.IndexFunc(r.Assets, func(a asset) bool { return a.Name == name })
	if i < 0 {
		return asset{}, false
	}

	return r.Assets[i], true
}

func digestFrom(text string) (digest [sha256.Size]byte, valid bool) {
	encoded, prefixed := strings.CutPrefix(text, digestPrefix)
	decoded, err := hex.DecodeString(encoded)
	if !prefixed || err != nil || len(decoded) != sha256.Size {
		return digest, false
	}

	return [sha256.Size]byte(decoded), true
}

func (s Source) SignedBundleOf(
	ctx context.Context,
	program trustedserviceprograms.PublishedProgram,
) ([]byte, error) {
	return boundeddownload.ContentAt(ctx, s.client, program.BundleAddress, maxBundleBytes)
}

func (s Source) ProgramOf(
	ctx context.Context,
	program trustedserviceprograms.PublishedProgram,
) ([]byte, error) {
	return boundeddownload.ContentAt(ctx, s.client, program.Address, maxProgramBytes)
}
