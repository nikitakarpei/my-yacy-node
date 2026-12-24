//go:build !linux

package serviceconnections

import "errors"

var errNoChannels = errors.New("this operating system has no connection channels")

func channelConnections(int) (Connections, error) {
	return Connections{}, errNoChannels
}
