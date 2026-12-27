package node

import (
	"slices"
	"sync"

	"github.com/xicko/tsynapse/server/internal/config"
)

func (n *Node) Adapt(settings config.Node, executors []Executor) {
	n.adapting.Lock()
	defer n.adapting.Unlock()
	if n.finished {
		return
	}
	n.mutex.Lock()
	before := n.settings
	n.settings = settings
	n.mutex.Unlock()
	n.agreeOn(settings.HubDevice)
	var group sync.WaitGroup
	for _, executor := range executors {
		group.Go(func() { n.adapt(executor, before, settings) })
	}
	group.Wait()
}

func (n *Node) agreeOn(device string) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	n.hub.device = device
	if n.linkedTo != "" && n.unlink != nil && !n.hub.agrees(n.linkedTo) {
		n.lookout.Forget()
		n.unlink(errAnotherDevice)
	}
}

func (n *Node) adapt(executor Executor, before, settings config.Node) {
	capability := executor.Capability()
	known := n.find(capability)
	wanted := settings.Allows(string(capability))
	switch {
	case known == nil && !wanted:
		return
	case known != nil && wanted:
		if adapting, able := known.executor.(adaptable); able {
			adapting.Adapt(settings)
			known.checkSoon()
			return
		}
		if before.IsSameFor(string(capability), settings) {
			return
		}
	}
	if known != nil {
		n.remove(known)
		n.logger.Info("a capability was turned off", "capability", capability)
	}
	if !wanted {
		if unwanted, cares := executor.(optional); cares {
			unwanted.SwitchedOff()
		}
		n.tell()
		return
	}
	n.add(executor)
}

func (n *Node) remove(known *offer) {
	n.mutex.Lock()
	n.offers = slices.DeleteFunc(slices.Clone(n.offers), func(offer *offer) bool { return offer == known })
	n.mutex.Unlock()
	known.retire(turnedOff(known.capability()))
}

func (n *Node) add(executor Executor) {
	made := n.offer(executor, true)
	n.mutex.Lock()
	n.offers = append(slices.Clone(n.offers), made)
	n.mutex.Unlock()
	made.first = made.check()
	if n.begun {
		made.begin()
	}
}
