package agent

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var (
	errWorking = nodelink.Errorf(nodelink.CodeUnavailable, "the agent still works on its turn")
	errUntold  = nodelink.Errorf(nodelink.CodeUnavailable, "the hub does not know yet what the agent did last")
)

func (e *Executor) sendNext(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	request, err := readMessage(body)
	if err != nil {
		return nil, err
	}
	if running := e.find(request.SessionID); running != nil && running.run == request.Run {
		return nil, running.take(ctx, request, true)
	}
	if e.isUntold(request.SessionID) {
		return nil, errUntold
	}
	return nil, errNotRunning
}

func readMessage(body json.RawMessage) (nodelink.AgentSend, error) {
	var request nodelink.AgentSend
	if err := json.Unmarshal(body, &request); err != nil || (strings.TrimSpace(request.Text) == "" && len(request.Attachments) == 0) {
		return request, nodelink.Errorf(nodelink.CodeInvalid, "the message is not valid")
	}
	return request, nil
}

func (e *Executor) isUntold(sessionID string) bool {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	box := e.boxes[sessionID]
	return box != nil && !box.isEmpty()
}

func (s *session) take(ctx context.Context, request nodelink.AgentSend, afterTurn bool) error {
	s.taking.Lock()
	defer s.taking.Unlock()
	if request.MessageID != "" && slices.Contains(s.taken, request.MessageID) {
		return nil
	}
	if afterTurn && !s.isResting() {
		return errWorking
	}
	if err := s.awaitRest(); err != nil {
		return err
	}
	attached, err := s.collect(ctx, request.Attachments)
	if err != nil {
		return err
	}
	if err := s.send(prompt{text: request.Text, attached: attached, messageID: request.MessageID, afterTurn: afterTurn}); err != nil {
		if !errors.Is(err, errHalting) && !errors.Is(err, errStopping) && !errors.Is(err, errWorking) {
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

func (s *session) isResting() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.isAtRest()
}

func (s *session) isAtRest() bool {
	return s.state == stateIdle && len(s.asking) == 0
}

func (s *session) send(said prompt) error {
	if !isCommand(said.text) {
		said.preface = joined(said.preface, s.tracker.tellsOfTakenBack(s.id))
	}
	said.id = uuid.NewString()
	said.begins = s.beginTurn(said) && !said.beginsNoTurn()
	s.pace.begins()
	err := s.hand(said)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.state != stateWorking {
		s.noteTurn(false)
	}
	return err
}

func (s *session) beginTurn(said prompt) (begins bool) {
	s.mutex.Lock()
	begins = !s.inTurn && s.ending == "" && s.conversation != nil && !s.isHalting()
	s.inTurn = s.inTurn || begins
	s.mutex.Unlock()
	if begins {
		s.tracker.turnBegins(s.id, said, true)
	}
	return begins
}

func (s *session) noteTurn(isOn bool) {
	if s.inTurn == isOn {
		return
	}
	s.inTurn = isOn
	if isOn {
		s.tracker.turnBegins(s.id, prompt{}, false)
		return
	}
	s.tracker.turnEnds(s.id)
}

func (s *session) hand(said prompt) error {
	s.mutex.Lock()
	talk := s.conversation
	s.mutex.Unlock()
	if talk == nil {
		return errNotRunning
	}
	said.taken = func() error { return s.takes(talk, said) }
	return talk.send(said)
}

func (s *session) takes(talk conversation, said prompt) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	switch {
	case s.ending != "":
		return errNotRunning
	case s.halted != "":
		return errHalting
	case s.stopping != nil:
		return errStopping
	case said.afterTurn && !s.isAtRest():
		return errWorking
	}
	s.add(nodelink.AgentEvent{Kind: "prompt", Text: said.text, Attachments: said.ids(), MessageID: said.messageID, Said: &nodelink.AgentPromptPlace{ID: said.id, Begins: said.begins}, SetsLoop: setsLoop(talk, said)}, true)
	s.awaitsAfter(said)
	s.enter(stateWorking)
	return nil
}

func (s *session) withFiles(ctx context.Context, decision nodelink.AgentDecision) nodelink.AgentDecision {
	for index, answer := range decision.Answers {
		if len(answer.Attachments) == 0 {
			continue
		}
		files, err := s.collect(ctx, answer.Attachments)
		if err != nil {
			s.problem("the pictures and files of an answer did not reach the agent")
			answer.Text = joined(answer.Text, filesMissing)
		}
		answer.Text, answer.Attachments = withList(answer.Text, answerFilesHeading, files), nil
		decision.Answers[index] = answer
	}
	return decision
}
