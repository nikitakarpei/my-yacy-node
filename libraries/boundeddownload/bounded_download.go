// Package boundeddownload downloads the content at an address, up to an amount of bytes.
package boundeddownload

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
)

var (
	ErrUnexpectedStatus = errors.New("the server answered with an unexpected status")
	ErrTooLarge         = errors.New("the content is too large")
)

func ContentAt(
	ctx context.Context,
	client *http.Client,
	address string,
	maxBytes int64,
) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("ask for %s: %w", address, err)
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("ask for %s: %w", address, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %d for %s", ErrUnexpectedStatus, response.StatusCode, address)
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", address, err)
	}
	if int64(len(content)) > maxBytes {
		return nil, fmt.Errorf("%w: %s", ErrTooLarge, address)
	}

	return content, nil
}
