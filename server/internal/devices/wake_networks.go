package devices

import (
	"slices"
	"sync"

	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type nodeNetworks struct {
	mutex  sync.Mutex
	byNode map[string][]nodelink.WakeNetwork
}

func (n *nodeNetworks) set(nodeID string, networks []nodelink.WakeNetwork) (isNew bool) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	if n.byNode == nil {
		n.byNode = map[string][]nodelink.WakeNetwork{}
	}
	isNew = !slices.Equal(n.byNode[nodeID], networks)
	n.byNode[nodeID] = networks
	return isNew
}

func (n *nodeNetworks) of(nodeID string) []nodelink.WakeNetwork {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	return n.byNode[nodeID]
}

type sleeper struct {
	deviceID string
	cards    []store.DeviceCard
	places   map[string]store.DevicePlace
}

func (s *Service) networksBeside(asleep sleeper, nodeID string) (networks []nodelink.WakeNetwork, isBeside bool) {
	reported := s.networks.of(nodeID)
	if shared := sharedNetworks(asleep.cards, reported); len(shared) > 0 {
		return shared, true
	}
	own, isKnown := asleep.places[asleep.deviceID]
	theirs, isHelperKnown := asleep.places[nodeID]
	if !isKnown || !isHelperKnown || own.PlaceID != theirs.PlaceID {
		return nil, false
	}
	if len(reported) == 0 {
		return nil, true
	}
	around := slices.DeleteFunc(slices.Clone(reported), func(network nodelink.WakeNetwork) bool {
		return !network.Prefix.Contains(own.Address) || hasAnotherRouter(asleep.cards, network)
	})
	return around, len(around) > 0
}

func hasAnotherRouter(cards []store.DeviceCard, network nodelink.WakeNetwork) bool {
	return network.Router != "" && slices.ContainsFunc(cards, func(card store.DeviceCard) bool {
		return card.Network == network.Prefix && len(card.RouterMacAddress) > 0 && card.RouterMacAddress.String() != network.Router
	})
}

func sharedNetworks(cards []store.DeviceCard, networks []nodelink.WakeNetwork) []nodelink.WakeNetwork {
	return slices.DeleteFunc(slices.Clone(networks), func(network nodelink.WakeNetwork) bool {
		return network.Router == "" || !slices.ContainsFunc(cards, func(card store.DeviceCard) bool {
			return card.Network == network.Prefix && card.RouterMacAddress.String() == network.Router
		})
	})
}
