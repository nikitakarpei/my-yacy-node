// Package connectionchannel carries connections between two processes over the one socket they
// share, so that a process without network access reaches others and is reached. The side that
// dials makes a connected pair of sockets and hands one end over with the address it asks for. The
// other side accepts that end, and reads the address as the local address of the connection. It
// refuses an address when it closes the connection. A closed listener leaves the channel open for
// dialing.
package connectionchannel

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"syscall"
	"time"
)

const (
	channelNetwork    = "unixpacket"
	connectionNetwork = "connectionchannel"
	maxAddressBytes   = 512
	descriptorBytes   = 4
)

var (
	ErrNotAChannel      = errors.New("not a connected sequenced-packet socket")
	ErrBrokenConnection = errors.New("the other side handed over no usable connection")
)

type Channel struct {
	socket *net.UnixConn
}

func Open(descriptor int) (*Channel, error) {
	connection, err := connectionOver(descriptor)
	if err != nil {
		return nil, fmt.Errorf("open connection channel %d: %w", descriptor, err)
	}
	socket, isUnix := connection.(*net.UnixConn)
	if !isUnix || socket.LocalAddr().Network() != channelNetwork {
		return nil, errors.Join(
			fmt.Errorf("open connection channel %d: %w", descriptor, ErrNotAChannel),
			connection.Close(),
		)
	}
	return &Channel{socket: socket}, nil
}

func connectionOver(descriptor int) (net.Conn, error) {
	file := os.NewFile(uintptr(descriptor), connectionNetwork)
	if file == nil {
		return nil, ErrNotAChannel
	}
	defer func() { _ = file.Close() }()
	connection, err := net.FileConn(file)
	if err != nil {
		return nil, fmt.Errorf("use descriptor %d: %w", descriptor, err)
	}
	return connection, nil
}

func (c *Channel) DialContext(_ context.Context, _, address string) (net.Conn, error) {
	ends, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("make a connection to %s: %w", address, err)
	}
	keptEnd, handedEnd := ends[0], ends[1]
	defer func() { _ = syscall.Close(handedEnd) }()
	connection, err := connectionOver(keptEnd)
	if err != nil {
		return nil, fmt.Errorf("make a connection to %s: %w", address, err)
	}
	_, _, err = c.socket.WriteMsgUnix([]byte(address), syscall.UnixRights(handedEnd), nil)
	if err != nil {
		return nil, errors.Join(
			fmt.Errorf("hand over a connection to %s: %w", address, err),
			connection.Close(),
		)
	}
	return connection, nil
}

func (c *Channel) Listener() net.Listener {
	return listener{channel: c}
}

type listener struct {
	channel *Channel
}

func (l listener) Accept() (net.Conn, error) {
	connection, err := l.channel.Accept()
	if errors.Is(err, os.ErrDeadlineExceeded) {
		return nil, net.ErrClosed
	}
	return connection, err
}

func (c *Channel) Accept() (net.Conn, error) {
	address, control := make(
		[]byte,
		maxAddressBytes,
	), make(
		[]byte,
		syscall.CmsgSpace(descriptorBytes),
	)
	addressBytes, controlBytes, flags, _, err := c.socket.ReadMsgUnix(address, control)
	descriptors := descriptorsIn(control[:controlBytes])
	if err != nil {
		closeEach(descriptors)
		return nil, fmt.Errorf("accept a connection: %w", err)
	}
	if len(descriptors) != 1 || flags&(syscall.MSG_TRUNC|syscall.MSG_CTRUNC) != 0 {
		closeEach(descriptors)
		return nil, ErrBrokenConnection
	}
	connection, err := connectionOver(descriptors[0])
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBrokenConnection, err)
	}
	return acceptedConnection{
		Conn:          connection,
		dialedAddress: dialedAddress(address[:addressBytes]),
	}, nil
}

func descriptorsIn(control []byte) []int {
	messages, _ := syscall.ParseSocketControlMessage(control)
	var descriptors []int
	for _, message := range messages {
		handed, _ := syscall.ParseUnixRights(&message)
		descriptors = append(descriptors, handed...)
	}
	return descriptors
}

func closeEach(descriptors []int) {
	for _, descriptor := range descriptors {
		_ = syscall.Close(descriptor)
	}
}

type acceptedConnection struct {
	net.Conn
	dialedAddress dialedAddress
}

func (c acceptedConnection) LocalAddr() net.Addr {
	return c.dialedAddress
}

type dialedAddress string

func (dialedAddress) Network() string {
	return connectionNetwork
}

func (a dialedAddress) String() string {
	return string(a)
}

func (l listener) Addr() net.Addr {
	return l.channel.socket.LocalAddr()
}

func (l listener) Close() error {
	if err := l.channel.socket.SetReadDeadline(time.Unix(1, 0)); err != nil {
		return fmt.Errorf("stop accepting connections: %w", err)
	}
	return nil
}

func (c *Channel) Close() error {
	if err := c.socket.Close(); err != nil {
		return fmt.Errorf("close connection channel: %w", err)
	}
	return nil
}
