package agent

import (
	"context"
	"errors"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (s *session) take(ctx context.Context, request nodelink.AgentSend) error {
	s.taking.Lock()
	defer s.taking.Unlock()
	if request.MessageID != "" && slices.Contains(s.taken, request.MessageID) {
		return nil
	}
	if err := s.awaitRest(); err != nil {
		return err
	}
	attached, err := s.collect(ctx, request.Attachments)
	if err != nil {
		return err
	}
	if err := s.send(prompt{text: request.Text, attached: attached}); err != nil {
		if !errors.Is(err, errHalting) && !errors.Is(err, errStopping) {
			s.problem("the agent did not take the last message")
		}
		return err
	}
	s.remember(request.MessageID)
	return nil
}

func (s *session) collect(ctx context.Context, wanted []nodelink.AgentAttachment) ([]attached, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(s.context, cancel)()
	found, err := s.attachments.collect(ctx, s.id, wanted)
	if err != nil && s.context.Err() != nil {
		return nil, errNotRunning
	}
	return found, err
}

func (s *session) remember(messageID string) {
	if messageID != "" {
		s.taken = append(s.taken[max(0, len(s.taken)-takenLimit+1):], messageID)
	}
}

func (s *session) send(said prompt) error {
	s.mutex.Lock()
	if s.ending != "" || s.conversation == nil {
		s.mutex.Unlock()
		return errNotRunning
	}
	if s.halted != "" {
		s.mutex.Unlock()
		return errHalting
	}
	if s.stopping != nil {
		s.mutex.Unlock()
		return errStopping
	}
	talk := s.conversation
	s.add(nodelink.AgentEvent{Kind: "prompt", Text: said.text, Attachments: said.ids()}, true)
	s.enter(stateWorking)
	s.mutex.Unlock()
	return talk.send(said)
}
