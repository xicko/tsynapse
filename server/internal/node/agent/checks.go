package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/ownerkey"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	shownFolder = 40

	skipsChecksDetail = "may do everything without asking now, as you allowed with your fingerprint"
	skippedDetail     = "allowed by this computer, because this session may do everything"
	checksAgainDetail = "goes by its approval policy again"
	limitEndsSkipping = "goes by its approval policy again, because the usage limit is reached"
	endOfSkipping     = "goes by its approval policy again, because the program of the agent ended"
)

var (
	errOnlyReads     = nodelink.Errorf(nodelink.CodeUnavailable, "the agent may only read. Choose another approval policy first")
	errPlanFirst     = nodelink.Errorf(nodelink.CodeUnavailable, "the plan of the agent needs your yes first")
	errBadSignature  = nodelink.Errorf(nodelink.CodeForbidden, "the signature does not fit, so nothing was changed")
	errAskedTooLate  = nodelink.Errorf(nodelink.CodeUnavailable, "this took too long, so nothing was changed. Try it again")
	errNoComputerID  = nodelink.Errorf(nodelink.CodeUnavailable, "Tailscale on this computer does not answer")
	errAutoStays     = nodelink.Errorf(nodelink.CodeUnavailable, "the agent did not leave Auto, so nothing was changed")
	errUnknownWishes = nodelink.Errorf(nodelink.CodeInvalid, "the request is not valid")
)

type ownerConsent struct {
	place func() (ownerkey.Place, error)
	self  func(ctx context.Context) (id, name string, err error)
}

func (c *ownerConsent) keys() ([]ownerkey.PublicKey, error) {
	place, err := c.place()
	if err != nil {
		return nil, err
	}
	return place.KeysFor(ownerkey.WithoutChecks)
}

func (e *Executor) askOwner(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentOwnerAsk
	if json.Unmarshal(body, &request) != nil {
		return nil, errUnknownWishes
	}
	running, err := e.runningAs(request.SessionID, request.Run)
	if err != nil {
		return nil, err
	}
	if err := running.whyNotSkipChecks(); err != nil {
		return nil, err
	}
	keys, err := e.consent.keys()
	if err != nil && !errors.Is(err, ownerkey.ErrNotAllowed) {
		e.logger.Warn("the keys of the owner cannot be used", "error", err)
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "%s", whyNoKey(err))
	}
	if !slices.ContainsFunc(keys, func(key ownerkey.PublicKey) bool { return bytes.Equal(key.Encoded(), request.PublicKey) }) {
		program, err := os.Executable()
		if err != nil {
			return nil, err
		}
		return nodelink.AgentOwnerAsked{Program: program}, nil
	}
	id, name, err := e.consent.self(ctx)
	if err != nil || id == "" || name == "" {
		e.logger.Warn("this computer does not know its own name", "error", err)
		return nil, errNoComputerID
	}
	folder := shorten.Line(visible(filepath.Base(running.directory)), shownFolder)
	about := wording.Say("Every command and every change to a file without asking you: %s in the folder “%s”, until its program ends.", running.title, folder)
	asked := running.owner.Ask(ownerkey.Statement{
		Action: ownerkey.WithoutChecks, Subject: running.id, About: about.In(wording.Nearest(request.Language)), Computer: id, ComputerName: name,
	})
	return nodelink.AgentOwnerAsked{Statement: &asked}, nil
}

func whyNoKey(err error) string {
	for _, known := range []error{ownerkey.ErrNoPlace, ownerkey.ErrAdministrator, ownerkey.ErrWritable} {
		if errors.Is(err, known) {
			return known.Error()
		}
	}
	return "the file with the keys of the owner cannot be read"
}

func (e *Executor) skipChecks(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentSkipChecks
	if json.Unmarshal(body, &request) != nil {
		return nil, errUnknownWishes
	}
	running, err := e.runningAs(request.SessionID, request.Run)
	if err != nil {
		return nil, err
	}
	keys, err := e.consent.keys()
	if err == nil {
		err = running.owner.Agreed(ownerkey.WithoutChecks, running.id, request.Signature, keys)
	}
	if err != nil {
		e.logger.Warn("a session keeps its checks", "session", running.id, "error", err)
		if errors.Is(err, ownerkey.ErrNotAsked) {
			return nil, errAskedTooLate
		}
		return nil, errBadSignature
	}
	event, err := running.skipChecks(ctx)
	if err != nil {
		return nil, err
	}
	e.logger.Warn("a session works without checks", "session", running.id, "run", running.run)
	return nodelink.AgentChecksChanged{Event: event}, nil
}

func (e *Executor) checkAgain(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentCheckAgain
	if json.Unmarshal(body, &request) != nil {
		return nil, errUnknownWishes
	}
	running, err := e.runningAs(request.SessionID, request.Run)
	if err != nil {
		return nil, err
	}
	return nodelink.AgentChecksChanged{Event: running.checkAgain(ctx, checksAgainDetail)}, nil
}

func (e *Executor) runningAs(sessionID string, run int64) (*session, error) {
	running := e.find(sessionID)
	if running == nil || running.run != run {
		return nil, errNotRunning
	}
	return running, nil
}

func (s *session) whyNotSkipChecks() error {
	s.mutex.Lock()
	talk, isOver := s.conversation, s.ending != ""
	s.mutex.Unlock()
	switch {
	case isOver || talk == nil:
		return errNotRunning
	case s.planning.Load():
		return errPlanFirst
	case talk.choices().policy == policyReadOnly:
		return errOnlyReads
	}
	return nil
}

func (s *session) skipChecks(ctx context.Context) (event int64, err error) {
	s.taking.Lock()
	defer s.taking.Unlock()
	if err := s.whyNotSkipChecks(); err != nil {
		return 0, err
	}
	if err := s.conversation.pauseAuto(ctx, true); err != nil {
		return 0, errAutoStays
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.ending != "" {
		return 0, errNotRunning
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	s.skipsChecks = true
	return s.add(nodelink.AgentEvent{Kind: "state", Detail: skipsChecksDetail}, true), nil
}

func (s *session) checkAgain(ctx context.Context, detail string) (event int64) {
	s.mutex.Lock()
	event = s.stopSkipping(detail)
	s.mutex.Unlock()
	if event == 0 {
		return 0
	}
	s.returnToAuto(ctx)
	return event
}

func (s *session) returnToAuto(ctx context.Context) {
	if err := s.conversation.pauseAuto(ctx, false); err != nil {
		s.logger.Warn("an agent asks instead of working in Auto", "session", s.id, "error", err)
	}
}

func (s *session) stopSkipping(detail string) (event int64) {
	if !s.skipsChecks {
		return 0
	}
	s.skipsChecks = false
	return s.add(nodelink.AgentEvent{Kind: "state", Detail: detail, ChecksAgain: true}, true)
}

func (s *session) stopSkippingAtLimit() {
	if s.stopSkipping(limitEndsSkipping) != 0 {
		go s.returnToAuto(s.context)
	}
}

func (s *session) maySkip(asked asking) bool {
	isForTheOwner := asked.kind != "" || asked.id != ""
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if isForTheOwner || !s.skipsChecks || s.planning.Load() || s.ending != "" || s.isHalting() {
		return false
	}
	s.add(nodelink.AgentEvent{Kind: "state", Tool: shorten.Bytes(visible(asked.tool), nameLimit), Detail: skippedDetail}, true)
	return true
}
