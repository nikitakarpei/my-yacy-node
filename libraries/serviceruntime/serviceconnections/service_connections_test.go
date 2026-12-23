package serviceconnections_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"syscall"
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/connectionchannel"
	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/serviceconnections"
)

type dial = func(ctx context.Context, network, address string) (net.Conn, error)

func TestWithoutAChannelTheServiceUsesTheNetwork(t *testing.T) {
	connections, err := serviceconnections.Open(
		context.Background(), serviceconnections.NoChannel, "127.0.0.1:0",
	)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	serveMetrics(t, connections.Ops)

	assertMetricsAnswer(t, connections.Dial, connections.Ops.Addr().String())
}

func TestWithoutAChannelAnUnusableOpsAddressFails(t *testing.T) {
	if _, err := serviceconnections.Open(
		context.Background(), serviceconnections.NoChannel, "nowhere:-1",
	); err == nil {
		t.Error("opened, want an error")
	}
}

func TestWithAChannelTheServiceIsReachedAndReachesOthersOverIt(t *testing.T) {
	ends, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_SEQPACKET|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatalf("socket pair: %v", err)
	}
	app, err := connectionchannel.Open(ends[1])
	if err != nil {
		t.Fatalf("open the app side: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	connections, err := serviceconnections.Open(context.Background(), ends[0], "nowhere:-1")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	serveMetrics(t, connections.Ops)

	assertMetricsAnswer(t, app.DialContext, "metrics:80")

	reached, err := connections.Dial(context.Background(), "tcp", "broker:4222")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = reached.Close() }()
	offered, err := app.Accept()
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	defer func() { _ = offered.Close() }()
	if offered.LocalAddr().String() != "broker:4222" {
		t.Errorf("address = %q, want broker:4222", offered.LocalAddr())
	}
}

func TestADescriptorThatIsNoChannelFails(t *testing.T) {
	if _, err := serviceconnections.Open(context.Background(), 1<<20, "127.0.0.1:0"); err == nil {
		t.Error("opened, want an error")
	}
}

func serveMetrics(t *testing.T, ops net.Listener) {
	t.Helper()
	server := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, "metrics")
		}),
		ReadHeaderTimeout: time.Minute,
	}
	go func() { _ = server.Serve(ops) }()
	t.Cleanup(func() { _ = server.Close() })
}

func assertMetricsAnswer(t *testing.T, dial dial, address string) {
	t.Helper()
	transport := &http.Transport{DialContext: dial}
	defer transport.CloseIdleConnections()
	request, err := http.NewRequestWithContext(
		context.Background(), http.MethodGet, "http://"+address, nil,
	)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	response, err := (&http.Client{Transport: transport}).Do(request)
	if err != nil {
		t.Fatalf("get metrics: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil || string(body) != "metrics" {
		t.Errorf("metrics = %q, %v", body, err)
	}
}
