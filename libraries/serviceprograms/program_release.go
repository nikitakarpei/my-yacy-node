package serviceprograms

import (
	"context"
	"crypto/sha256"
)

type ProgramRelease struct {
	Tag            string
	ProgramDigest  [sha256.Size]byte
	ProgramAddress string
	BundleAddress  string
}

type ReleaseSource interface {
	ReleasesNewestFirst(ctx context.Context) ([]ProgramRelease, error)
	SignedBundleOf(ctx context.Context, release ProgramRelease) ([]byte, error)
	ProgramOf(ctx context.Context, release ProgramRelease) ([]byte, error)
}
