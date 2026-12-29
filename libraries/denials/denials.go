// Package denials tells which app releases and service programs are denied: genuine, but no
// longer accepted. The denials come from a JSON document at an address, and the last ones that
// were read stay in a cache file. An app release is denied from a time on. A service program is
// denied when it was built in a denied period.
package denials

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/boundeddownload"
	"github.com/nikitakarpei/yacy-rwi-node/filereplacement"
)

const (
	Address = "https://raw.githubusercontent.com/nikitakarpei/my-yacy-node/main/" +
		"libraries/denials/denials.json"

	maxDocumentBytes = 1 << 20
)

type Observer interface {
	DenialsUnread(ctx context.Context, cause error)
	CacheUnread(ctx context.Context, cause error)
	CacheUnwritten(ctx context.Context, cause error)
}

type Denials struct {
	guard     sync.RWMutex
	lastRead  readDocument
	client    *http.Client
	address   string
	cachePath string
	observer  Observer
}

type readDocument struct {
	ReadAt   time.Time `json:"readAt"`
	Document Document  `json:"document"`
}

func Open(
	ctx context.Context,
	client *http.Client,
	address, cachePath string,
	observer Observer,
) *Denials {
	denials := &Denials{client: client, address: address, cachePath: cachePath, observer: observer}
	if err := denials.readCache(); err != nil {
		observer.CacheUnread(ctx, err)
	}

	return denials
}

func (d *Denials) readCache() error {
	content, err := os.ReadFile(d.cachePath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read the cached denials: %w", err)
	}
	var cached readDocument
	if err := json.Unmarshal(content, &cached); err != nil {
		return fmt.Errorf("read the cached denials: %w", err)
	}
	d.lastRead = cached

	return nil
}

func (d *Denials) Refresh(ctx context.Context, now time.Time) {
	content, err := boundeddownload.ContentAt(ctx, d.client, d.address, maxDocumentBytes)
	if err != nil {
		d.observer.DenialsUnread(ctx, err)

		return
	}
	document, err := DocumentFrom(content)
	if err != nil {
		d.observer.DenialsUnread(ctx, err)

		return
	}
	d.replaceWith(ctx, readDocument{ReadAt: now, Document: document})
}

func (d *Denials) replaceWith(ctx context.Context, read readDocument) {
	d.guard.Lock()
	d.lastRead = read
	d.guard.Unlock()
	content, err := json.Marshal(read)
	if err == nil {
		err = filereplacement.Replace(d.cachePath, content)
	}
	if err != nil {
		d.observer.CacheUnwritten(ctx, err)
	}
}

func (d *Denials) ReadAt() time.Time {
	d.guard.RLock()
	defer d.guard.RUnlock()

	return d.lastRead.ReadAt
}

func (d *Denials) AppReleaseDeniedFrom(signingCertificate string) (from time.Time, denied bool) {
	d.guard.RLock()
	defer d.guard.RUnlock()
	for _, release := range d.lastRead.Document.DeniedAppReleases {
		if release.SigningCertificate == signingCertificate &&
			(!denied || release.DeniedFrom.Before(from)) {
			from, denied = release.DeniedFrom, true
		}
	}

	return from, denied
}

func (d *Denials) DenyServiceProgram(service string, builtAt time.Time) bool {
	d.guard.RLock()
	defer d.guard.RUnlock()

	return slices.ContainsFunc(
		d.lastRead.Document.DeniedServicePrograms,
		func(denied DeniedServicePrograms) bool {
			return denied.Service == service && denied.include(builtAt)
		},
	)
}
