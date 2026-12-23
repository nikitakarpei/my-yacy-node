// Package http asks another process, over HTTP, to sign statements and to tell whether its key
// signed one. The other process gets each statement whole, so it can refuse to sign it.
package http

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/attestedstatements"
)

const (
	PathSignedStatements = "signed-statements"
	PathSignatureChecks  = "signature-checks"

	contentTypeJSON = "application/json"
	answerDeadline  = time.Minute
)

var ErrRefused = errors.New("the statement signer refused")

type SigningRequest struct {
	Statement   []byte `json:"statement"`
	TimeStamped bool   `json:"timeStamped"`
}

type SignatureCheckRequest struct {
	Statement []byte `json:"statement"`
	Signature []byte `json:"signature"`
}

type SignatureCheck struct {
	OwnSignature bool `json:"ownSignature"`
}

type Dial = func(ctx context.Context, network, address string) (net.Conn, error)

type StatementSigningObserver interface {
	StatementNotSigned(ctx context.Context, cause error)
	SignatureNotChecked(ctx context.Context, cause error)
}

type StatementSigner struct {
	signerURL *url.URL
	client    *http.Client
	observer  StatementSigningObserver
}

func New(signerURL *url.URL, dial Dial, observer StatementSigningObserver) StatementSigner {
	return StatementSigner{
		signerURL: signerURL,
		client: &http.Client{
			Transport: &http.Transport{DialContext: dial},
			Timeout:   answerDeadline,
		},
		observer: observer,
	}
}

func (s StatementSigner) Sign(
	ctx context.Context,
	statement []byte,
	stamping attestedstatements.TimeStamping,
) (attestedstatements.Bundle, bool) {
	var bundle attestedstatements.Bundle
	err := s.ask(ctx, PathSignedStatements, SigningRequest{
		Statement: statement, TimeStamped: stamping == attestedstatements.TimeStamped,
	}, &bundle)
	if err != nil {
		s.observer.StatementNotSigned(ctx, err)

		return nil, false
	}

	return bundle, true
}

func (s StatementSigner) ask(ctx context.Context, path string, question, answer any) error {
	encoding, _ := json.Marshal(question) //nolint:errchkjson // bytes and booleans only.
	request, err := http.NewRequestWithContext(
		ctx, http.MethodPost, s.signerURL.JoinPath(path).String(), bytes.NewReader(encoding),
	)
	if err != nil {
		return fmt.Errorf("make the request: %w", err)
	}
	request.Header.Set("Content-Type", contentTypeJSON)
	response, err := s.client.Do(request)
	if err != nil {
		return fmt.Errorf("ask the statement signer: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: %s", ErrRefused, response.Status)
	}
	if err := json.UnmarshalRead(response.Body, answer); err != nil {
		return fmt.Errorf("read the answer: %w", err)
	}

	return nil
}

func (s StatementSigner) IsOwnSignature(ctx context.Context, statement, signature []byte) bool {
	var check SignatureCheck
	err := s.ask(ctx, PathSignatureChecks, SignatureCheckRequest{
		Statement: statement, Signature: signature,
	}, &check)
	if err != nil {
		s.observer.SignatureNotChecked(ctx, err)

		return false
	}

	return check.OwnSignature
}
