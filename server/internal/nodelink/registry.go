package nodelink

import (
	"context"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	stillAlive = 10 * time.Second

	everyNode Capability = "node"
)

type Registry struct {
	mutex sync.RWMutex
	links map[string]*Link
}

type Link struct {
	NodeID       string
	TookOver     bool
	capabilities atomic.Pointer[[]Capability]
	peer         *Peer
}

func (l *Link) Use(capabilities []Capability) {
	used := slices.Clone(capabilities)
	l.capabilities.Store(&used)
}

func (l *Link) End(capability Capability) {
	l.peer.endCalls(capability, Errorf(CodeForbidden, "the hub no longer uses %s on this computer", capability))
}

func (l *Link) Tell(ctx context.Context, method string, parameters any) error {
	return l.peer.Call(ctx, method, parameters, nil)
}

func (l *Link) Close() {
	_ = l.peer.connection.CloseNow()
}

func (l *Link) Uses(capability Capability) bool {
	return slices.Contains(*l.capabilities.Load(), capability)
}

func (l *Link) Covers(method string) bool {
	capability := capabilityOf(method)
	return capability == everyNode || l.Uses(capability)
}

func capabilityOf(method string) Capability {
	capability, _, _ := strings.Cut(method, ".")
	return Capability(capability)
}

func NewRegistry() *Registry {
	return &Registry{links: map[string]*Link{}}
}

func (r *Registry) Add(nodeID string, capabilities []Capability, peer *Peer) *Link {
	link := &Link{NodeID: nodeID, peer: peer}
	link.Use(capabilities)
	r.mutex.Lock()
	previous := r.links[nodeID]
	isOther := previous != nil && previous.peer != peer
	link.TookOver = isOther && previous.peer.heardWithin(stillAlive)
	r.links[nodeID] = link
	r.mutex.Unlock()
	if isOther {
		_ = previous.peer.connection.CloseNow()
	}
	return link
}

func (r *Registry) Holds(link *Link) bool {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	return r.links[link.NodeID] == link
}

func (r *Registry) Remove(link *Link) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.links[link.NodeID] != link {
		return false
	}
	delete(r.links, link.NodeID)
	return true
}

func (r *Registry) Link(nodeID string) (*Link, bool) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	link, found := r.links[nodeID]
	return link, found
}

func (r *Registry) NodeIDs() []string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	return slices.AppendSeq([]string{}, maps.Keys(r.links))
}

func (r *Registry) WithCapability(capability Capability) []string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	var nodeIDs []string
	for nodeID, link := range r.links {
		if link.Uses(capability) {
			nodeIDs = append(nodeIDs, nodeID)
		}
	}
	slices.Sort(nodeIDs)
	return nodeIDs
}

func (r *Registry) Call(ctx context.Context, nodeID, method string, parameters, result any) error {
	link, err := r.find(nodeID, method)
	if err != nil {
		return err
	}
	return link.peer.Call(ctx, method, parameters, result)
}

func (r *Registry) Open(ctx context.Context, nodeID, method string, parameters any) (*Stream, error) {
	link, err := r.find(nodeID, method)
	if err != nil {
		return nil, err
	}
	return link.peer.Open(ctx, method, parameters)
}

func (r *Registry) find(nodeID, method string) (*Link, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	link, found := r.links[nodeID]
	if !found {
		return nil, ErrDisconnected
	}
	if !link.Covers(method) {
		return nil, Errorf(CodeUnavailable, "the hub does not use %s on this computer", capabilityOf(method))
	}
	return link, nil
}
