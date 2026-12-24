package connectionchannel_test

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/connectionchannel"
)

func socketPair(t *testing.T, socketType int) [2]int {
	t.Helper()
	ends, err := syscall.Socketpair(syscall.AF_UNIX, socketType|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatalf("socket pair: %v", err)
	}
	return ends
}

func openChannel(t *testing.T, descriptor int) *connectionchannel.Channel {
	t.Helper()
	channel, err := connectionchannel.Open(descriptor)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = channel.Close() })
	return channel
}

func channelEnds(t *testing.T) (program, app *connectionchannel.Channel) {
	t.Helper()
	ends := socketPair(t, syscall.SOCK_SEQPACKET)
	return openChannel(t, ends[0]), openChannel(t, ends[1])
}

func dialed(t *testing.T, channel *connectionchannel.Channel, address string) net.Conn {
	t.Helper()
	connection, err := channel.DialContext(context.Background(), "tcp", address)
	if err != nil {
		t.Fatalf("dial %s: %v", address, err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return connection
}

func accepted(t *testing.T, channel *connectionchannel.Channel) net.Conn {
	t.Helper()
	connection, err := channel.Accept()
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return connection
}

func TestADialedConnectionReachesTheOtherSideWithItsAddress(t *testing.T) {
	program, app := channelEnds(t)

	for _, side := range []struct{ dialing, accepting *connectionchannel.Channel }{
		{program, app}, {app, program},
	} {
		near := dialed(t, side.dialing, "broker:4222")
		far := accepted(t, side.accepting)

		if far.LocalAddr().String() != "broker:4222" {
			t.Errorf("address = %q, want broker:4222", far.LocalAddr())
		}
		assertCarries(t, near, far, "request")
		assertCarries(t, far, near, "response")
	}
}

func assertCarries(t *testing.T, from, to net.Conn, text string) {
	t.Helper()
	if _, err := io.WriteString(from, text); err != nil {
		t.Fatalf("write: %v", err)
	}
	received := make([]byte, len(text))
	if _, err := io.ReadFull(to, received); err != nil || string(received) != text {
		t.Errorf("received %q, %v, want %q", received, err, text)
	}
}

func TestConnectionsDialedTogetherStayApart(t *testing.T) {
	program, app := channelEnds(t)
	broker, signer := dialed(t, program, "broker:4222"), dialed(t, program, "signer:80")
	farBroker, farSigner := accepted(t, app), accepted(t, app)

	assertCarries(t, signer, farSigner, "statement")
	assertCarries(t, broker, farBroker, "message")
}

func TestARefusedConnectionEnds(t *testing.T) {
	program, app := channelEnds(t)
	near := dialed(t, program, "elsewhere:80")

	if err := accepted(t, app).Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	if _, err := near.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Errorf("read = %v, want the end", err)
	}
}

func TestAChannelWhoseOtherSideIsGoneNeitherAcceptsNorDials(t *testing.T) {
	program, app := channelEnds(t)
	if err := app.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	if _, err := program.Accept(); !errors.Is(err, io.EOF) {
		t.Errorf("accept = %v, want the end", err)
	}
	if _, err := program.DialContext(context.Background(), "tcp", "broker:4222"); err == nil {
		t.Error("dial succeeded, want an error")
	}
}

func TestAClosedListenerLeavesTheChannelOpenForDialing(t *testing.T) {
	program, app := channelEnds(t)
	listener := program.Listener()
	ended := make(chan error, 1)
	go func() {
		_, err := listener.Accept()
		ended <- err
	}()

	if err := listener.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	if err := <-ended; !errors.Is(err, net.ErrClosed) {
		t.Errorf("accept = %v, want %v", err, net.ErrClosed)
	}
	assertCarries(t, dialed(t, program, "broker:4222"), accepted(t, app), "message")
}

func TestAcceptRefusesAMessageWithoutExactlyOneConnection(t *testing.T) {
	handed := socketPair(t, syscall.SOCK_STREAM)
	notASocket, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() {
		_, _, _ = syscall.Close(handed[0]), syscall.Close(handed[1]), notASocket.Close()
	})
	for name, message := range map[string]struct {
		address     string
		descriptors []int
	}{
		"no connection":    {"broker:4222", nil},
		"two connections":  {"broker:4222", handed[:]},
		"not a socket":     {"broker:4222", []int{int(notASocket.Fd())}},
		"too long address": {strings.Repeat("a", 4096), handed[:1]},
	} {
		ends := socketPair(t, syscall.SOCK_SEQPACKET)
		app := openChannel(t, ends[1])
		var control []byte
		if message.descriptors != nil {
			control = syscall.UnixRights(message.descriptors...)
		}
		err := syscall.Sendmsg(ends[0], []byte(message.address), control, nil, 0)
		if err != nil {
			t.Fatalf("%s: send: %v", name, err)
		}

		if _, err := app.Accept(); !errors.Is(err, connectionchannel.ErrBrokenConnection) {
			t.Errorf("%s: accept = %v, want %v", name, err, connectionchannel.ErrBrokenConnection)
		}
		_ = syscall.Close(ends[0])
	}
}

func TestOpenRefusesWhatIsNoChannel(t *testing.T) {
	stream := socketPair(t, syscall.SOCK_STREAM)
	t.Cleanup(func() { _ = syscall.Close(stream[1]) })

	for name, descriptor := range map[string]int{
		"stream socket": stream[0],
		"unopened":      1 << 20,
		"negative":      -1,
	} {
		if _, err := connectionchannel.Open(descriptor); err == nil {
			t.Errorf("%s: opened, want an error", name)
		}
	}
}
