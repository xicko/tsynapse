package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

const storeTimeout = 5 * time.Second

type session struct {
	service *Service
	caller  identity.Caller
	peer    *nodelink.Peer
	link    *nodelink.Link
}

func (s *session) hello(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var hello nodelink.Hello
	if err := json.Unmarshal(body, &hello); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the hello message is not valid")
	}
	s.service.linking.Lock()
	defer s.service.linking.Unlock()
	if s.link != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "hello was already sent")
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	return struct{}{}, s.join(ctx, hello)
}

func (s *session) join(ctx context.Context, hello nodelink.Hello) error {
	capabilities := make([]string, 0, len(hello.Capabilities))
	for _, capability := range hello.Capabilities {
		capabilities = append(capabilities, string(capability))
	}
	slices.Sort(capabilities)
	err := s.service.queries.ConnectNode(ctx, store.ConnectNodeParams{
		ID:           s.caller.DeviceID,
		Name:         s.caller.DeviceName,
		Version:      hello.Version,
		Os:           hello.OS,
		Arch:         hello.Arch,
		Capabilities: capabilities,
	})
	if err != nil {
		return fmt.Errorf("store the node: %w", err)
	}
	s.link = s.service.registry.Add(s.caller.DeviceID, hello, s.peer)
	s.service.dependencies.Events.Publish(events.NodeUpdated, events.NodeData{NodeID: s.caller.DeviceID})
	return nil
}

func (s *session) leave() {
	s.service.linking.Lock()
	defer s.service.linking.Unlock()
	if s.link == nil || !s.service.registry.Remove(s.link) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	if err := s.service.queries.DisconnectNode(ctx, s.caller.DeviceID); err != nil {
		s.service.dependencies.Logger.Error("store a node disconnect", "node", s.caller.DeviceID, "error", err)
	}
	s.service.dependencies.Events.Publish(events.NodeUpdated, events.NodeData{NodeID: s.caller.DeviceID})
}
