package serviceconnections

import "github.com/nikitakarpei/yacy-rwi-node/serviceruntime/connectionchannel"

func channelConnections(descriptor int) (Connections, error) {
	channel, err := connectionchannel.Open(descriptor)
	if err != nil {
		return Connections{}, err
	}
	return Connections{Dial: channel.DialContext, Ops: channel.Listener()}, nil
}
