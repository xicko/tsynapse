package nodelink

import (
	"context"
	"maps"
	"slices"
	"sync"
)

type Registry struct {
	mutex sync.RWMutex
	links map[string]*Link
}

type Link struct {
	NodeID string
	Hello  Hello
	peer   *Peer
}

func NewRegistry() *Registry {
	return &Registry{links: map[string]*Link{}}
}

func (r *Registry) Add(nodeID string, hello Hello, peer *Peer) *Link {
	link := &Link{NodeID: nodeID, Hello: hello, peer: peer}
	r.mutex.Lock()
	previous := r.links[nodeID]
	r.links[nodeID] = link
	r.mutex.Unlock()
	if previous != nil && previous.peer != peer {
		_ = previous.peer.connection.CloseNow()
	}
	return link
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
		if slices.Contains(link.Hello.Capabilities, capability) {
			nodeIDs = append(nodeIDs, nodeID)
		}
	}
	slices.Sort(nodeIDs)
	return nodeIDs
}

func (r *Registry) Call(ctx context.Context, nodeID, method string, parameters, result any) error {
	link, err := r.find(nodeID)
	if err != nil {
		return err
	}
	return link.peer.Call(ctx, method, parameters, result)
}

func (r *Registry) Open(ctx context.Context, nodeID, method string, parameters any) (*Stream, error) {
	link, err := r.find(nodeID)
	if err != nil {
		return nil, err
	}
	return link.peer.Open(ctx, method, parameters)
}

func (r *Registry) find(nodeID string) (*Link, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	link, found := r.links[nodeID]
	if !found {
		return nil, ErrDisconnected
	}
	return link, nil
}
