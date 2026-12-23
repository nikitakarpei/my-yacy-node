package pagerwiassembly_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/attestedstatements"
	pagerwi "github.com/nikitakarpei/yacy-rwi-node/pagerwi/assembly"
)

func TestStatementSignerOverIsAbsentWithoutASignerURL(t *testing.T) {
	if signer := (pagerwi.ServiceConfig{}).StatementSignerOver(
		(&net.Dialer{}).DialContext,
	); signer != nil {
		t.Errorf("signer = %v, want none", signer)
	}
}

func TestStatementSignerOverAsksTheSignerThroughTheDialer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "{}")
	}))
	t.Cleanup(server.Close)
	env := requiredEnv()
	env[pagerwi.EnvStatementSignerURL] = "http://signer:80"
	cfg, err := pagerwi.LoadServiceConfig(envFrom(env))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	var dialed []string
	signer := cfg.StatementSignerOver(
		func(ctx context.Context, network, address string) (net.Conn, error) {
			dialed = append(dialed, address)
			return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
		},
	)

	bundle, signed := signer.Sign(
		context.Background(), []byte("statement"), attestedstatements.NotTimeStamped,
	)

	if !signed || string(bundle) != "{}" || strings.Join(dialed, " ") != "signer:80" {
		t.Errorf("bundle = %s, %v over %v", bundle, signed, dialed)
	}
}
