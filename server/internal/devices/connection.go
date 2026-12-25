package devices

import (
	"tailscale.com/ipn/ipnstate"
)

type ConnectionWay string

const (
	wayDirect    ConnectionWay = "direct"
	wayRelay     ConnectionWay = "relay"
	wayPeerRelay ConnectionWay = "peer-relay"
	wayIdle      ConnectionWay = "idle"
)

type Connection struct {
	Way   ConnectionWay `json:"way" enum:"direct,relay,peer-relay,idle" doc:"How Tailscale reaches it from the hub: direct, through a relay of Tailscale, through another device of the tailnet, or idle when nothing was sent for two minutes"`
	Relay string        `json:"relay,omitempty" doc:"The relay of Tailscale that it is nearest to, like fra"`
}

func connectionsOf(status *ipnstate.Status, online isOnline) *map[string]Connection {
	connections := make(map[string]Connection, len(status.Peer))
	for _, peer := range status.Peer {
		if online(peer) {
			connections[string(peer.ID)] = Connection{Way: wayTo(peer), Relay: peer.Relay}
		}
	}
	return &connections
}

func wayTo(peer *ipnstate.PeerStatus) ConnectionWay {
	switch {
	case !peer.Active:
		return wayIdle
	case peer.CurAddr != "":
		return wayDirect
	case peer.PeerRelay != "":
		return wayPeerRelay
	default:
		return wayRelay
	}
}

func (s *Service) connectionTo(deviceID string) *Connection {
	known := s.connections.Load()
	if known == nil {
		return nil
	}
	connection, found := (*known)[deviceID]
	if !found {
		return nil
	}
	return &connection
}
