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

	"github.com/nikitakarpei/yacy-rwi-node/serviceprograms"
	"github.com/nikitakarpei/yacy-rwi-node/serviceprograms/internal/boundeddownload"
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

func (s Source) ReleasesNewestFirst(
	ctx context.Context,
) ([]serviceprograms.ProgramRelease, error) {
	content, err := boundeddownload.ContentAt(ctx, s.client, s.listAddress, maxListBytes)
	if err != nil {
		return nil, err
	}
	var published []publishedRelease
	if err := json.Unmarshal(content, &published); err != nil {
		return nil, fmt.Errorf("read the releases at %s: %w", s.listAddress, err)
	}
	slices.SortStableFunc(published, func(a, b publishedRelease) int {
		return b.PublishedAt.Compare(a.PublishedAt)
	})
	var releases []serviceprograms.ProgramRelease
	for _, candidate := range published {
		if release, complete := s.programReleaseFrom(candidate); complete {
			releases = append(releases, release)
		}
	}

	return releases, nil
}

func (s Source) programReleaseFrom(
	published publishedRelease,
) (release serviceprograms.ProgramRelease, complete bool) {
	program, hasProgram := published.assetNamed(s.programName)
	bundle, hasBundle := published.assetNamed(s.bundleName)
	digest, hasDigest := digestFrom(program.Digest)
	if !s.tagPattern.MatchString(published.TagName) || !hasProgram || !hasBundle || !hasDigest {
		return serviceprograms.ProgramRelease{}, false
	}

	return serviceprograms.ProgramRelease{
		Tag:            published.TagName,
		ProgramDigest:  digest,
		ProgramAddress: program.DownloadURL,
		BundleAddress:  bundle.DownloadURL,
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
	release serviceprograms.ProgramRelease,
) ([]byte, error) {
	return boundeddownload.ContentAt(ctx, s.client, release.BundleAddress, maxBundleBytes)
}

func (s Source) ProgramOf(
	ctx context.Context,
	release serviceprograms.ProgramRelease,
) ([]byte, error) {
	return boundeddownload.ContentAt(ctx, s.client, release.ProgramAddress, maxProgramBytes)
}
