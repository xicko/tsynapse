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
	guardEndsSkipping = "goes by its approval policy again, because this computer protects dangerous steps now"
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

var errGuardedSince = nodelink.Errorf(nodelink.CodeUnavailable, "this computer protects dangerous steps now, so nothing was changed. Try it again")

type ownerConsent struct {
	place func() (ownerkey.Place, error)
	self  func(ctx context.Context) (id, name string, err error)
}

func (c *ownerConsent) keys(action string) ([]ownerkey.PublicKey, error) {
	place, err := c.place()
	if err != nil {
		return nil, err
	}
	return place.KeysFor(action)
}

func (c *ownerConsent) guardsSteps() bool {
	place, err := c.place()
	return err == nil && place.IsOn(ownerkey.DangerousStep)
}

func (e *Executor) questionFor(ctx context.Context, running *session, publicKey []byte, wanted ownerkey.Statement) (nodelink.AgentOwnerAsked, error) {
	keys, err := e.consent.keys(wanted.Action)
	if err != nil && !errors.Is(err, ownerkey.ErrNotAllowed) {
		e.logger.Warn("the keys of the owner cannot be used", "error", err)
		return nodelink.AgentOwnerAsked{}, nodelink.Errorf(nodelink.CodeUnavailable, "%s", whyNoKey(err))
	}
	if !isAmong(keys, publicKey) {
		program, err := os.Executable()
		return nodelink.AgentOwnerAsked{Program: program}, err
	}
	id, name, err := e.consent.self(ctx)
	if err != nil || id == "" || name == "" {
		e.logger.Warn("this computer does not know its own name", "error", err)
		return nodelink.AgentOwnerAsked{}, errNoComputerID
	}
	wanted.Computer, wanted.ComputerName = id, name
	asked := running.owner.Ask(wanted)
	return nodelink.AgentOwnerAsked{Statement: &asked}, nil
}

func folderInWords(directory string) string {
	return shorten.Line(visible(filepath.Base(directory)), shownFolder)
}

func isAmong(keys []ownerkey.PublicKey, publicKey []byte) bool {
	return slices.ContainsFunc(keys, func(key ownerkey.PublicKey) bool { return bytes.Equal(key.Encoded(), publicKey) })
}

func (e *Executor) isAgreed(running *session, action, subject string, signature []byte) error {
	keys, err := e.consent.keys(action)
	if err == nil {
		err = running.owner.Agreed(action, subject, signature, keys)
	}
	if err == nil {
		return nil
	}
	e.logger.Warn("a signature does not count", "action", action, "subject", subject, "error", err)
	if errors.Is(err, ownerkey.ErrNotAsked) {
		return errAskedTooLate
	}
	return errBadSignature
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
	isGuarded := e.consent.guardsSteps()
	running.stepsWereNamed.Store(isGuarded)
	folder := folderInWords(running.directory)
	about := wording.Say("Every command and every change to a file without asking you: %s in the folder “%s”, until its program ends.", running.title, folder)
	if isGuarded {
		about = wording.Say("Every command and every change to a file without asking you, only dangerous steps still ask for your fingerprint: %s in the folder “%s”, until its program ends.", running.title, folder)
	}
	return e.questionFor(ctx, running, request.PublicKey, ownerkey.Statement{
		Action: ownerkey.WithoutChecks, Subject: running.id, About: about.In(wording.Nearest(request.Language)),
	})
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
	if err := e.isAgreed(running, ownerkey.WithoutChecks, running.id, request.Signature); err != nil {
		return nil, err
	}
	withSteps := running.stepsWereNamed.Load()
	if e.consent.guardsSteps() && !withSteps {
		return nil, errGuardedSince
	}
	event, err := running.skipChecks(ctx, withSteps)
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

func (s *session) skipChecks(ctx context.Context, withSteps bool) (event int64, err error) {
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
	s.skipsChecks, s.skipsSteps = true, !withSteps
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
	isGuarded := s.guardsSteps()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if isGuarded && s.skipsChecks && s.skipsSteps {
		s.stopSkipping(guardEndsSkipping)
		go s.returnToAuto(s.context)
	}
	if isForTheOwner || !s.skipsChecks || s.planning.Load() || s.ending != "" || s.isHalting() {
		return false
	}
	s.add(nodelink.AgentEvent{Kind: "state", Tool: shorten.Bytes(visible(asked.tool), nameLimit), Detail: skippedDetail}, true)
	return true
}
