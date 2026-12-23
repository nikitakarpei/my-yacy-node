package http_test

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/attestedstatements"
	statementsignershttp "github.com/nikitakarpei/yacy-rwi-node/attestedstatements/statementsigners/http"
)

const bundleEncoding = `{"mediaType":"bundle"}`

type recordedFailures struct {
	notSigned  []error
	notChecked []error
}

func (r *recordedFailures) StatementNotSigned(_ context.Context, cause error) {
	r.notSigned = append(r.notSigned, cause)
}

func (r *recordedFailures) SignatureNotChecked(_ context.Context, cause error) {
	r.notChecked = append(r.notChecked, cause)
}

func signerAnsweredBy(
	t *testing.T,
	answer http.HandlerFunc,
) (statementsignershttp.StatementSigner, *recordedFailures) {
	t.Helper()
	server := httptest.NewServer(answer)
	t.Cleanup(server.Close)
	signerURL, err := url.Parse("http://signer:80/statements")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	failures := &recordedFailures{}
	return statementsignershttp.New(
		signerURL,
		func(ctx context.Context, network, address string) (net.Conn, error) {
			if address != "signer:80" {
				t.Errorf("dialed %s, want signer:80", address)
			}
			return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
		},
		failures,
	), failures
}

func answering(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func TestSignGivesTheBundleTheSignerMadeOfTheWholeStatement(t *testing.T) {
	for stamping, timeStamped := range map[attestedstatements.TimeStamping]bool{
		attestedstatements.NotTimeStamped: false,
		attestedstatements.TimeStamped:    true,
	} {
		var asked statementsignershttp.SigningRequest
		signer, _ := signerAnsweredBy(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/statements/signed-statements" {
				t.Errorf("asked %s %s", r.Method, r.URL.Path)
			}
			if err := json.UnmarshalRead(r.Body, &asked); err != nil {
				t.Errorf("read the request: %v", err)
			}
			_, _ = w.Write([]byte(bundleEncoding))
		})

		bundle, signed := signer.Sign(context.Background(), []byte("statement"), stamping)

		if !signed || string(bundle) != bundleEncoding {
			t.Errorf("bundle = %s, %v", bundle, signed)
		}
		if string(asked.Statement) != "statement" || asked.TimeStamped != timeStamped {
			t.Errorf("asked = %+v, want time-stamped %v", asked, timeStamped)
		}
	}
}

func TestIsOwnSignatureGivesTheCheckOfTheSigner(t *testing.T) {
	signer, _ := signerAnsweredBy(t, func(w http.ResponseWriter, r *http.Request) {
		var asked statementsignershttp.SignatureCheckRequest
		if err := json.UnmarshalRead(r.Body, &asked); err != nil {
			t.Errorf("read the request: %v", err)
		}
		_ = json.MarshalWrite(w, statementsignershttp.SignatureCheck{
			OwnSignature: r.URL.Path == "/statements/signature-checks" &&
				string(asked.Statement) == "statement" && string(asked.Signature) == "own",
		})
	})

	if !signer.IsOwnSignature(context.Background(), []byte("statement"), []byte("own")) {
		t.Error("the own signature is not recognized")
	}
	if signer.IsOwnSignature(context.Background(), []byte("statement"), []byte("other")) {
		t.Error("another signature is recognized")
	}
}

func TestASignerThatGivesNoAnswerSignsAndRecognizesNothing(t *testing.T) {
	for name, answer := range map[string]http.HandlerFunc{
		"refusal":           answering(http.StatusForbidden, bundleEncoding),
		"unreadable answer": answering(http.StatusOK, "{"),
		"broken connection": func(http.ResponseWriter, *http.Request) {
			panic(http.ErrAbortHandler)
		},
	} {
		signer, failures := signerAnsweredBy(t, answer)

		if _, signed := signer.Sign(
			context.Background(), []byte("statement"), attestedstatements.TimeStamped,
		); signed {
			t.Errorf("%s: signed", name)
		}
		if signer.IsOwnSignature(context.Background(), []byte("statement"), []byte("own")) {
			t.Errorf("%s: signature recognized", name)
		}
		if len(failures.notSigned) != 1 || len(failures.notChecked) != 1 {
			t.Errorf("%s: reported %+v, want each failure once", name, failures)
		}
	}
}

func TestARefusalIsReportedAsOne(t *testing.T) {
	signer, failures := signerAnsweredBy(t, answering(http.StatusForbidden, ""))

	signer.Sign(context.Background(), []byte("statement"), attestedstatements.NotTimeStamped)

	if len(failures.notSigned) != 1 ||
		!errors.Is(failures.notSigned[0], statementsignershttp.ErrRefused) {
		t.Errorf("reported %v, want %v", failures.notSigned, statementsignershttp.ErrRefused)
	}
}
