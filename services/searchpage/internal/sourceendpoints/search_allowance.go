package sourceendpoints

import (
	"errors"
	"io"
	"sync/atomic"
)

var (
	errRequestLimit = errors.New("the search has no requests left")
	errSizeLimit    = errors.New("the answers of the search are too large")
)

type SearchAllowance struct {
	requests atomic.Int64
	bytes    atomic.Int64
}

func SearchAllowanceFrom(requests int64, bytes int64) *SearchAllowance {
	allowance := &SearchAllowance{}
	allowance.requests.Store(requests)
	allowance.bytes.Store(bytes)
	return allowance
}

func (a *SearchAllowance) takeRequest() bool {
	return a.requests.Add(-1) >= 0
}

func (a *SearchAllowance) limitedReaderOf(body io.Reader) io.Reader {
	return limitedReader{body: body, allowance: a}
}

type limitedReader struct {
	body      io.Reader
	allowance *SearchAllowance
}

func (r limitedReader) Read(buffer []byte) (int, error) {
	count, err := r.body.Read(buffer)
	if r.allowance.bytes.Add(-int64(count)) < 0 {
		return 0, errSizeLimit
	}
	return count, err //nolint:wrapcheck // io.Reader: io.EOF must stay unwrapped.
}
