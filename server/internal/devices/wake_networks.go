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

func (n *nodeNetworks) set(nodeID string, networks []nodelink.WakeNetwork) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	if n.byNode == nil {
		n.byNode = map[string][]nodelink.WakeNetwork{}
	}
	n.byNode[nodeID] = networks
}

func (n *nodeNetworks) of(nodeID string) []nodelink.WakeNetwork {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	return n.byNode[nodeID]
}

func sharedNetworks(cards []store.DeviceCard, networks []nodelink.WakeNetwork) []nodelink.WakeNetwork {
	return slices.DeleteFunc(slices.Clone(networks), func(network nodelink.WakeNetwork) bool {
		return network.Router == "" || !slices.ContainsFunc(cards, func(card store.DeviceCard) bool {
			return card.Network == network.Prefix && card.RouterMacAddress.String() == network.Router
		})
	})
}
