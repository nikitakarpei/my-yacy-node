package sourceendpoints_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpoints"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
)

const secret = "top-secret"

type recordingObserver struct {
	reasons []string
	errors  []string
}

func (o *recordingObserver) RequestFailed(_ context.Context, reason string, err error) {
	o.reasons = append(o.reasons, reason)
	o.errors = append(o.errors, err.Error())
}

func TestAnswerToSendsThePlannedRequestWithTheCredentials(t *testing.T) {
	var received *http.Request
	var receivedBody []byte
	sourceURL := sourceAnswering(t, func(w http.ResponseWriter, r *http.Request) {
		received = r
		receivedBody, _ = io.ReadAll(r.Body)
		w.Header().Set("X-Page", "1")
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, "found")
	})
	endpoint := endpointAt(t, sourceURL+"/api/?format=json", &recordingObserver{})

	answer := endpoint.AnswerTo(t.Context(), sourcecontract.Request{
		Method: http.MethodPost,
		Path:   "/web search",
		Query:  map[string][]string{"q": {"a b"}, "key": {"from the plugin"}},
		Headers: map[string][]string{
			"accept": {"application/json"}, "host": {"other.example"}, "x-token": {"guess"},
			"Accept-Encoding": {"br"},
		},
		Body: "payload",
	}, sourceendpoints.SearchAllowanceFrom(1, 100))

	if answer.Status != http.StatusAccepted || string(answer.Body) != "found" ||
		!reflect.DeepEqual(answer.Headers["X-Page"], []string{"1"}) {
		t.Errorf("answer = %+v, want the one of the source", answer)
	}
	if received.Method != http.MethodPost || received.URL.Path != "/api/web search" ||
		string(receivedBody) != "payload" {
		t.Errorf("received %s %s %q", received.Method, received.URL.Path, receivedBody)
	}
	wantQuery := url.Values{"format": {"json"}, "q": {"a b"}, "key": {secret}}
	if query := received.URL.Query(); !reflect.DeepEqual(query, wantQuery) {
		t.Errorf("query = %v, want %v", query, wantQuery)
	}
	if received.Header.Get("Accept") != "application/json" ||
		!reflect.DeepEqual(received.Header.Values("X-Token"), []string{secret}) ||
		received.Header.Get("Accept-Encoding") == "br" || received.Host == "other.example" {
		t.Errorf("headers = %v for %s", received.Header, received.Host)
	}
}

func TestAnswerToFollowsARedirectOnlyWithinTheSource(t *testing.T) {
	visited := false
	elsewhere := sourceAnswering(t, func(http.ResponseWriter, *http.Request) { visited = true })
	sourceURL := sourceAnswering(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/away":
			http.Redirect(w, r, elsewhere, http.StatusFound)
		case "/within":
			http.Redirect(w, r, "/target", http.StatusFound)
		case "/circle":
			http.Redirect(w, r, "/circle", http.StatusFound)
		}
	})
	endpoint := endpointAt(t, sourceURL, &recordingObserver{})
	allowance := sourceendpoints.SearchAllowanceFrom(3, 1000)

	within := endpoint.AnswerTo(t.Context(), getRequestOf("/within"), allowance)
	away := endpoint.AnswerTo(t.Context(), getRequestOf("/away"), allowance)
	circle := endpoint.AnswerTo(t.Context(), getRequestOf("/circle"), allowance)

	if within.Status != http.StatusOK {
		t.Errorf("redirect within the source gave %d, want its target", within.Status)
	}
	if circle.Status != http.StatusFound {
		t.Errorf("redirect in a circle gave %d, want the last redirect", circle.Status)
	}
	if away.Status != http.StatusFound || visited {
		t.Errorf("redirect away gave %d, visited %t, want it not followed", away.Status, visited)
	}
}

func TestAnswerToSaysWhyThereIsNoAnswer(t *testing.T) {
	sourceURL := sourceAnswering(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/silent" {
			<-r.Context().Done()
			return
		}
		_, _ = io.WriteString(w, strings.Repeat("x", 100))
	})
	closedServer := httptest.NewServer(http.NotFoundHandler())
	closedServer.Close()
	expired, cancel := context.WithTimeout(t.Context(), 0)
	defer cancel()
	for want, call := range map[string]struct {
		ctx       context.Context
		allowance *sourceendpoints.SearchAllowance
		sourceURL string
		request   sourcecontract.Request
	}{
		"timeout": {
			expired, sourceendpoints.SearchAllowanceFrom(1, 1000), sourceURL, getRequestOf("/silent"),
		},
		"connection_failure": {
			t.Context(), sourceendpoints.SearchAllowanceFrom(1, 1000), closedServer.URL,
			getRequestOf("/"),
		},
		"size_limit": {
			t.Context(), sourceendpoints.SearchAllowanceFrom(1, 99), sourceURL, getRequestOf("/"),
		},
		"request_limit": {
			t.Context(), sourceendpoints.SearchAllowanceFrom(0, 1000), sourceURL, getRequestOf("/"),
		},
	} {
		t.Run(want, func(t *testing.T) {
			observer := &recordingObserver{}
			answer := endpointAt(t, call.sourceURL, observer).
				AnswerTo(call.ctx, call.request, call.allowance)

			if answer.NoAnswerReason != want || answer.Status != 0 {
				t.Errorf("answer = %+v, want the reason %s", answer, want)
			}
			if !reflect.DeepEqual(observer.reasons, []string{want}) {
				t.Errorf("reported %v, want %s", observer.reasons, want)
			}
			if strings.Contains(strings.Join(observer.errors, " "), secret) {
				t.Errorf("reported a credential: %v", observer.errors)
			}
		})
	}
}

func TestAnswerToRefusesARequestThatIsNotHTTP(t *testing.T) {
	observer := &recordingObserver{}
	answer := endpointAt(t, "http://source.example", observer).AnswerTo(
		t.Context(),
		sourcecontract.Request{Method: "NO METHOD"},
		sourceendpoints.SearchAllowanceFrom(1, 1),
	)
	if answer.NoAnswerReason != sourcecontract.ConnectionFailureReason ||
		len(observer.reasons) != 1 {
		t.Errorf("answer = %+v, reported %v", answer, observer.reasons)
	}
}

func TestNamesOfCredentialsHoldNoValue(t *testing.T) {
	names := credentials.Names()
	want := sourcecontract.CredentialNames{Headers: []string{"X-Token"}, Query: []string{"key"}}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("names = %+v, want %+v", names, want)
	}
}

var credentials = sourceendpoints.Credentials{
	Headers: map[string]string{"X-Token": secret},
	Query:   map[string]string{"key": secret},
}

func getRequestOf(path string) sourcecontract.Request {
	return sourcecontract.Request{Method: http.MethodGet, Path: path}
}

func sourceAnswering(t *testing.T, answer http.HandlerFunc) string {
	t.Helper()
	server := httptest.NewServer(answer)
	t.Cleanup(server.Close)
	return server.URL
}

func endpointAt(
	t *testing.T,
	sourceURL string,
	observer sourceendpoints.Observer,
) *sourceendpoints.SourceEndpoint {
	t.Helper()
	parsedURL, err := url.Parse(sourceURL)
	if err != nil {
		t.Fatalf("parse %s: %v", sourceURL, err)
	}
	return sourceendpoints.New(
		parsedURL, credentials, (&net.Dialer{}).DialContext, observer,
	)
}
