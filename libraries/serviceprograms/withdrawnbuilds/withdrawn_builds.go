// Package withdrawnbuilds tells which builds of the services are withdrawn. The list comes from a
// JSON document at an address, and the last one that was read stays in a cache file.
package withdrawnbuilds

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/serviceprograms/internal/boundeddownload"
	"github.com/nikitakarpei/yacy-rwi-node/serviceprograms/internal/filereplacement"
)

const (
	Address = "https://raw.githubusercontent.com/nikitakarpei/my-yacy-node/main/" +
		"services/withdrawn-builds.json"

	maxDocumentBytes = 1 << 20
)

var (
	ErrMalformedDocument = errors.New("the list of withdrawn builds is malformed")
	servicePattern       = regexp.MustCompile("^[a-z]+$")
	commitPattern        = regexp.MustCompile("^[0-9a-f]{40}$")
)

type Observer interface {
	WithdrawnBuildsUnread(ctx context.Context, cause error)
	CacheUnread(ctx context.Context, cause error)
	CacheUnwritten(ctx context.Context, cause error)
}

type WithdrawnBuild struct {
	Service string `json:"service"`
	Commit  string `json:"commit"`
}

type List struct {
	guard     sync.RWMutex
	lastRead  readBuilds
	client    *http.Client
	address   string
	cachePath string
	observer  Observer
}

type readBuilds struct {
	ReadAt time.Time        `json:"readAt"`
	Builds []WithdrawnBuild `json:"builds"`
}

func Open(
	ctx context.Context,
	client *http.Client,
	address, cachePath string,
	observer Observer,
) *List {
	list := &List{client: client, address: address, cachePath: cachePath, observer: observer}
	if err := list.readCache(); err != nil {
		observer.CacheUnread(ctx, err)
	}

	return list
}

func (l *List) readCache() error {
	content, err := os.ReadFile(l.cachePath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read the cached withdrawn builds: %w", err)
	}
	var cached readBuilds
	if err := json.Unmarshal(content, &cached); err != nil {
		return fmt.Errorf("read the cached withdrawn builds: %w", err)
	}

	l.lastRead = cached

	return nil
}

func (l *List) Refresh(ctx context.Context, now time.Time) {
	content, err := boundeddownload.ContentAt(ctx, l.client, l.address, maxDocumentBytes)
	if err != nil {
		l.observer.WithdrawnBuildsUnread(ctx, err)

		return
	}
	builds, err := BuildsFrom(content)
	if err != nil {
		l.observer.WithdrawnBuildsUnread(ctx, err)

		return
	}
	l.replaceWith(ctx, readBuilds{ReadAt: now, Builds: builds})
}

func BuildsFrom(document []byte) ([]WithdrawnBuild, error) {
	var parsed struct {
		Schema          string           `json:"$schema"`
		WithdrawnBuilds []WithdrawnBuild `json:"withdrawnBuilds"`
	}
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&parsed); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMalformedDocument, err)
	}
	if parsed.WithdrawnBuilds == nil {
		return nil, fmt.Errorf("%w: no withdrawnBuilds list", ErrMalformedDocument)
	}
	for _, build := range parsed.WithdrawnBuilds {
		if !servicePattern.MatchString(build.Service) || !commitPattern.MatchString(build.Commit) {
			return nil, fmt.Errorf("%w: %+v", ErrMalformedDocument, build)
		}
	}

	return parsed.WithdrawnBuilds, nil
}

func (l *List) replaceWith(ctx context.Context, builds readBuilds) {
	l.guard.Lock()
	l.lastRead = builds
	l.guard.Unlock()
	content, err := json.Marshal(builds)
	if err == nil {
		err = filereplacement.Replace(l.cachePath, content)
	}
	if err != nil {
		l.observer.CacheUnwritten(ctx, err)
	}
}

func (l *List) ReadAt() time.Time {
	l.guard.RLock()
	defer l.guard.RUnlock()

	return l.lastRead.ReadAt
}

func (l *List) Includes(service, commit string) bool {
	l.guard.RLock()
	defer l.guard.RUnlock()

	return slices.Contains(l.lastRead.Builds, WithdrawnBuild{Service: service, Commit: commit})
}
