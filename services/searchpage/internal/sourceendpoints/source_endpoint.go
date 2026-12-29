// Package sourceendpoints sends the requests that a source plugin plans to the address of the
// source. Every request and redirect stays at the scheme, host and port of that address. The
// credentials are added after the plugin planned the request, so the plugin never holds them. A
// request without an answer is reported to the observer and gives the plugin the reason.
package sourceendpoints

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/textproto"
	"net/url"
	"slices"
	"strings"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcecontract"
)

const redirectLimit = 5

type Dial = func(ctx context.Context, network, address string) (net.Conn, error)

type Observer interface {
	RequestFailed(ctx context.Context, reason string, err error)
}

type Credentials struct {
	Headers map[string]string `json:"headers"`
	Query   map[string]string `json:"query"`
}

func (c Credentials) Names() sourcecontract.CredentialNames {
	return sourcecontract.CredentialNames{
		Headers: slices.Sorted(maps.Keys(c.Headers)),
		Query:   slices.Sorted(maps.Keys(c.Query)),
	}
}

type SourceEndpoint struct {
	observer    Observer
	client      *http.Client
	address     *url.URL
	credentials Credentials
}

func New(
	address *url.URL,
	credentials Credentials,
	dial Dial,
	observer Observer,
) *SourceEndpoint {
	return &SourceEndpoint{
		observer:    observer,
		address:     address,
		credentials: credentials,
		client: &http.Client{
			Transport: &http.Transport{DialContext: dial},
			CheckRedirect: func(redirect *http.Request, earlier []*http.Request) error {
				if len(earlier) >= redirectLimit ||
					redirect.URL.Scheme != address.Scheme || redirect.URL.Host != address.Host {
					return http.ErrUseLastResponse
				}
				return nil
			},
		},
	}
}

func (e *SourceEndpoint) AnswerTo(
	ctx context.Context,
	plannedRequest sourcecontract.Request,
	allowance *SearchAllowance,
) sourcecontract.Answer {
	if !allowance.takeRequest() {
		return e.noAnswerFor(ctx, errRequestLimit)
	}
	request, err := e.requestFrom(ctx, plannedRequest)
	if err != nil {
		return e.noAnswerFor(ctx, err)
	}
	response, err := e.client.Do(request)
	if err != nil {
		return e.noAnswerFor(ctx, withoutAddress(err))
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(allowance.limitedReaderOf(response.Body))
	if err != nil {
		return e.noAnswerFor(ctx, err)
	}
	return sourcecontract.Answer{
		Status:  response.StatusCode,
		Headers: response.Header,
		Body:    body,
	}
}

func (e *SourceEndpoint) requestFrom(
	ctx context.Context,
	plannedRequest sourcecontract.Request,
) (*http.Request, error) {
	request, err := http.NewRequestWithContext(
		ctx, plannedRequest.Method, e.address.String(), strings.NewReader(plannedRequest.Body),
	)
	if err != nil {
		return nil, fmt.Errorf("build the request: %w", withoutAddress(err))
	}
	request.URL.Path = strings.TrimSuffix(e.address.Path, "/") + plannedRequest.Path
	request.URL.RawPath = ""
	request.URL.RawQuery = e.queryFrom(plannedRequest).Encode()
	request.Header = e.headersFrom(plannedRequest)
	return request, nil
}

func (e *SourceEndpoint) queryFrom(plannedRequest sourcecontract.Request) url.Values {
	query := e.address.Query()
	maps.Copy(query, plannedRequest.Query)
	for name, value := range e.credentials.Query {
		query.Set(name, value)
	}
	return query
}

func (e *SourceEndpoint) headersFrom(plannedRequest sourcecontract.Request) http.Header {
	headers := http.Header{}
	for name, values := range plannedRequest.Headers {
		if !isTransportHeader(name) {
			headers[textproto.CanonicalMIMEHeaderKey(name)] = values
		}
	}
	for name, value := range e.credentials.Headers {
		headers.Set(name, value)
	}
	return headers
}

func isTransportHeader(name string) bool {
	switch textproto.CanonicalMIMEHeaderKey(name) {
	case "Accept-Encoding", "Connection", "Content-Length", "Host", "Keep-Alive",
		"Proxy-Authorization", "Proxy-Connection", "Te", "Trailer", "Transfer-Encoding", "Upgrade":
		return true
	default:
		return false
	}
}

func (e *SourceEndpoint) noAnswerFor(ctx context.Context, err error) sourcecontract.Answer {
	reason := noAnswerReasonOf(err)
	e.observer.RequestFailed(ctx, reason, err)
	return sourcecontract.Answer{NoAnswerReason: reason}
}

func noAnswerReasonOf(err error) string {
	var networkError net.Error
	switch {
	case errors.Is(err, errRequestLimit):
		return sourcecontract.RequestLimitReason
	case errors.Is(err, errSizeLimit):
		return sourcecontract.SizeLimitReason
	case errors.As(err, &networkError) && networkError.Timeout():
		return sourcecontract.TimeoutReason
	default:
		return sourcecontract.ConnectionFailureReason
	}
}

func withoutAddress(err error) error {
	var addressError *url.Error
	if errors.As(err, &addressError) {
		return addressError.Err
	}
	return err
}
