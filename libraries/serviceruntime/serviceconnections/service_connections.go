// Package serviceconnections gives a service its outgoing connections and its operations listener:
// over the network, or, when the service was started with a connection channel, over that channel
// only.
package serviceconnections

import (
	"context"
	"net"

	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/connectionchannel"
	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/servergroup"
)

const NoChannel = 0

type Connections struct {
	Dial func(ctx context.Context, network, address string) (net.Conn, error)
	Ops  net.Listener
}

func Open(ctx context.Context, channelDescriptor int, opsAddr string) (Connections, error) {
	if channelDescriptor == NoChannel {
		return networkConnections(ctx, opsAddr)
	}
	return channelConnections(channelDescriptor)
}

func networkConnections(ctx context.Context, opsAddr string) (Connections, error) {
	ops, err := servergroup.Listen(ctx, opsAddr)
	if err != nil {
		return Connections{}, err
	}
	return Connections{Dial: (&net.Dialer{}).DialContext, Ops: ops}, nil
}

func channelConnections(descriptor int) (Connections, error) {
	channel, err := connectionchannel.Open(descriptor)
	if err != nil {
		return Connections{}, err
	}
	return Connections{Dial: channel.DialContext, Ops: channel.Listener()}, nil
}
