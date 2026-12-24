package trustedserviceprograms

import (
	"context"
	"crypto/sha256"
)

type PublishedProgram struct {
	Tag           string
	Digest        [sha256.Size]byte
	Address       string
	BundleAddress string
}

type ProgramSource interface {
	ProgramsNewestFirst(ctx context.Context) ([]PublishedProgram, error)
	SignedBundleOf(ctx context.Context, published PublishedProgram) ([]byte, error)
	ProgramOf(ctx context.Context, published PublishedProgram) ([]byte, error)
}
