package agent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xicko/tsynapse/server/internal/livetext"
	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/node/agent/sites"
	"github.com/xicko/tsynapse/server/internal/node/throttle"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/ownerkey"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	stateWorking = "working"
	stateIdle    = "idle"
	stateStopped = "stopped"
	stateFailed  = "failed"

	messageLimit = 64 << 10
	outputLimit  = 16 << 10
	reasonLimit  = 500
	nameLimit    = 200
	takenLimit   = 100

	endedReason      = "the agent ended unexpectedly"
	shutdownReason   = "tsynapse on this computer was stopped, send a message to continue"
	turnedOffReason  = "agents were turned off on this computer"
	folderReason     = "agents may no longer work in this folder"
	untrustedReason  = "the hub stopped using agents on this computer, send a message to continue"
	unansweredDetail = "stopped, because nobody answered"
	missingReason    = "the last output before the stop is missing, because the computer already held as much as it may keep for the hub"
)

var (
	errHalting    = nodelink.Errorf(nodelink.CodeUnavailable, "the agent is stopping, because nobody answered it, try again in a moment")
	errNotRunning = nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
)

type session struct {
	id    string
	run   int64
	title string

	directory     string
	copy          workingCopy
	answerSeconds int64
	attachments   *attachments
	limits        *limitBoard
	consent       *ownerConsent
	tracker       *tracker
	withoutAuto   string
	suggests      bool
	isQuiet       bool
	skills        givenSkills
	limit         *limitKeeper
	queueProgram  string
	carry         carrier
	upload        uploader
	pageShelves   func() []string
	sites         *sites.Keeper
	named         sites.Named
	filesNamed    func(ctx context.Context, asked *session, answer string) []nodelink.AgentNamedFile
	begunAt       time.Time

	box     *outbox
	hub     *hubLink
	logger  *slog.Logger
	timing  timing
	context context.Context
	cancel  context.CancelFunc
	asking  chan struct{}
	done    chan struct{}
	missing atomic.Bool

	live    *livetext.Board
	blocks  int64
	landing string

	stepsWereNamed atomic.Bool

	taking sync.Mutex
	taken  []string
	place  *nodelink.AgentAnswerPlace

	mutex        sync.Mutex
	state        string
	inTurn       bool
	ending       string
	reason       string
	interrupted  bool
	limited      time.Time
	awaited      time.Time
	process      *process
	crew         *crew.Desk
	conversation conversation
	idleTimer    *pausable
	paused       bool
	pausedAt     time.Time
	resumedAt    time.Time
	idleSince    time.Time
	background   int64
	rounds       []nodelink.AgentLoop
	helpers      map[string]bool
	told         nodelink.AgentRoom
	running      nodelink.AgentRunning
	pace         goalPace
	acting       nodelink.AgentActing
	repeats      map[string]string
	planning     *atomic.Bool
	skipsChecks  bool
	skipsSteps   bool
	steps        map[string]*dangerousStep
	halted       string
	haltTimer    *pausable
	stopping     chan struct{}
	turn         context.Context
	unknown      unknownKinds
	withdraw     context.CancelFunc
}

type timing struct {
	answer time.Duration
	idle   time.Duration
	work   time.Duration
	halt   time.Duration
	hook   time.Duration
}

func (t timing) with(answerSeconds int64) timing {
	if answerSeconds > 0 {
		longest := int64(nodelink.LongestAnswer / time.Second)
		t.answer = time.Duration(min(answerSeconds, longest))*time.Second + answerMargin
	}
	return t
}

func newSession(id string, number int64, box *outbox, hub *hubLink, timing timing, logger *slog.Logger) *session {
	ctx, cancel := context.WithCancel(context.Background())
	turn, withdraw := context.WithCancel(ctx)
	return &session{
		id:       id,
		run:      number,
		box:      box,
		hub:      hub,
		logger:   logger,
		timing:   timing,
		context:  ctx,
		cancel:   cancel,
		asking:   make(chan struct{}, askingLimit),
		done:     make(chan struct{}),
		live:     livetext.NewBoard(),
		turn:     turn,
		withdraw: withdraw,
		skills:   noSkills(),
		planning: &atomic.Bool{},
		begunAt:  time.Now(),
	}
}

func (s *session) open(provider provider, program string, request nodelink.AgentStart, directory string, attached []attached) error {
	s.remember(request.MessageID)
	s.title = titles[provider.name()]
	settings := s.runOf(program, request, directory)
	launched, err := provider.launch(settings)
	if err != nil {
		s.neverRan()
		return fmt.Errorf("prepare the agent: %w", err)
	}
	relay := &relay{ready: make(chan struct{})}
	process, err := startProcess(s.context, processOptions{
		program:     program,
		arguments:   launched.arguments,
		directory:   directory,
		environment: launched.environment,
		sessionID:   s.id,
		receive:     relay.receive,
		skipped:     func() { s.problem("a message from the agent was too long to read") },
		remember:    roster{folder: s.box.folder, sessionID: s.id, logger: s.logger}.save,
		enter:       func(process int) *throttle.Place { return s.limit.enter(s.context, directory, s.id, process) },
	})
	if err != nil {
		launched.close()
		s.neverRan()
		return err
	}
	talk := provider.converse(settings, process.write)
	s.mutex.Lock()
	s.process, s.conversation = process, talk
	if request.WaitsUntil != nil {
		s.awaited = *request.WaitsUntil
	}
	s.mutex.Unlock()
	err = s.send(prompt{text: request.Prompt, attached: attached, messageID: request.MessageID, preface: prefaceFor(request, directory)})
	relay.connect(talk)
	go s.follow(process, launched.close)
	if err != nil {
		s.end(stateFailed, "the agent did not take the prompt")
	}
	return err
}

func (s *session) runOf(program string, request nodelink.AgentStart, directory string) run {
	planning := &atomic.Bool{}
	planning.Store(request.Plans)
	settings := run{
		sessionID:   s.id,
		attachments: s.attachments.folderOf(s.id),
		program:     program,
		directory:   directory,
		model:       request.Model,
		effort:      request.Effort,
		policy:      request.ApprovalPolicy,
		resumeToken: request.ResumeToken,
		startsAnew:  request.Recap != "",
		withoutAuto: s.withoutAuto,
		suggests:    s.suggests,
		patience:    s.timing.answer,
		goOn:        request.GoOn,
		asks:        request.Asks || request.Plans,
		deviceID:    request.DeviceID,
		planning:    planning,
		report:      s,
		live:        s,
		limits:      s.limits,
		skills:      s.skills,
		serversOff:  othersThanOurs(request.MCPServersOff),
		decide:      s.decide,
		crew:        s.openCrew(request),

		queueProgram: s.queueProgram,
		fork:         request.Fork,
	}
	settings.requests = newClaudeRequests(s.timing.hook, settings.consents)
	settings.loops = &claudeLoops{report: s}
	settings.loops.stop(request.StoppedLoops, false)
	return settings
}

func (s *session) neverRan() {
	s.giveBack()
	s.cancel()
	close(s.done)
}

func (s *session) giveBack() {
	s.closeCrew()
	s.skills.giveBack()
}

func (s *session) follow(process *process, closeLaunched func()) {
	<-process.exited
	process.stop()
	process.drain()
	s.conversation.leave()
	s.cancel()
	closeLaunched()
	s.giveBack()
	s.conclude(process)
	close(s.done)
}

func (s *session) conclude(process *process) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	defer s.live.Clear()
	if s.isHalting() && s.ending == "" {
		s.enter(stateIdle)
	}
	if s.idleTimer != nil {
		s.idleTimer.Stop()
	}
	if s.haltTimer != nil {
		s.haltTimer.Stop()
	}
	if s.missing.Load() {
		s.add(nodelink.AgentEvent{Kind: "error", Text: missingReason}, true)
	}
	s.stopSkipping(endOfSkipping)
	s.tellOfLostWork()
	s.tellOfLostHelpers()
	s.noteTurn(false)
	ending, reason := s.ending, s.reason
	if ending == "" && s.state != stateIdle {
		ending, reason = stateFailed, endedReason
		if status := exitStatus(process.failure); status != "" {
			reason = fmt.Sprintf("the agent ended unexpectedly, %s", status)
		}
		if output := strings.TrimSpace(process.errors.text()); output != "" {
			s.add(nodelink.AgentEvent{Kind: "error", Text: shorten.Counted(output, outputLimit)}, true)
		}
	}
	if ending == stateStopped || ending == stateFailed {
		s.add(nodelink.AgentEvent{Kind: "state", State: ending, Detail: reason, Interrupted: s.interrupted, Unknown: s.unknown.take()}, true)
	}
	s.logger.Info("an agent ended", "session", s.id, "run", s.run, "state", ending)
}

func exitStatus(err error) string {
	if exited, ok := errors.AsType[*exec.ExitError](err); ok {
		return exited.Error()
	}
	return ""
}

func (s *session) end(state, reason string) {
	s.mutex.Lock()
	if s.ending == "" {
		s.ending, s.reason = state, reason
	}
	process := s.process
	s.mutex.Unlock()
	s.cancel()
	if process != nil {
		process.stop()
	}
}

func (s *session) isStopped() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.ending == stateStopped
}

func (s *session) add(event nodelink.AgentEvent, always bool) (number int64) {
	event.Run = s.run
	event.At = time.Now().UTC()
	s.named.Read(event.Text)
	number = s.box.add(s.context, event, always)
	if number == 0 {
		s.missing.Store(true)
	}
	return number
}

func (s *session) message(text string) {
	if strings.TrimSpace(text) != "" {
		s.goesOn()
		s.answered(nil)
		event := nodelink.AgentEvent{Kind: "message", Text: shorten.Counted(text, messageLimit)}
		if s.filesNamed != nil {
			event.Names = s.filesNamed(s.context, s, text)
		}
		s.landed(s.add(event, false))
	}
}

func (s *session) tool(used step, arguments string) {
	s.goesOn()
	s.pace.meets("tool", used.tool, arguments)
	if s.leavesOut(used) {
		return
	}
	if used.starts.ID != "" {
		s.mutex.Lock()
		s.noteHelper(used.starts.ID, true)
		s.mutex.Unlock()
	}
	event := used.event("tool")
	event.Detail = arguments
	s.add(event, false)
}

func (s *session) result(used step, done stepResult) {
	s.pace.meets("result", used.tool, done.output)
	if s.leavesOut(used) {
		return
	}
	event := used.event("result")
	event.Text, event.Changes = shorten.Counted(done.output, used.limit()), done.changes
	if done.failed {
		event.Detail = "failed"
	}
	s.landed(s.add(event, false))
}

func (s *session) problem(text string) {
	s.add(nodelink.AgentEvent{Kind: "error", Text: shorten.Counted(text, outputLimit)}, true)
}

func (s *session) resumeWith(token string) {
	if len(token) > nameLimit {
		s.problem("the agent named its conversation in a way that cannot be used to continue it")
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.add(nodelink.AgentEvent{Kind: "state", ResumeToken: token}, true)
}

func (s *session) working() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.state == stateIdle {
		s.awaited = time.Time{}
	}
	s.enter(stateWorking)
}

func (s *session) idle() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.enter(stateIdle)
}

func (s *session) enter(state string) {
	if s.ending != "" || s.state == state {
		return
	}
	s.state = state
	s.noteTurn(state == stateWorking)
	event := nodelink.AgentEvent{Kind: "state", State: state}
	if state == stateIdle {
		s.staysLimited()
	}
	if state == stateIdle && !s.limited.IsZero() {
		until := s.limited
		event.Detail, event.WaitsUntil = limitDetail, &until
		s.stopSkippingAtLimit()
	}
	s.limited = time.Time{}
	if state == stateIdle {
		if s.isHalting() {
			s.dropRounds()
		}
		s.rest(&event)
		s.tellPlace(&event)
		event.Unknown = s.unknown.take()
		s.live.Clear()
	}
	s.add(event, true)
	if s.idleTimer != nil {
		s.idleTimer.Stop()
	}
	if state == stateIdle {
		s.idleSince = time.Now()
		s.idleTimer = s.after(s.timing.idle, s.closeIdle)
	}
}

func (s *session) isBusy() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.ending == "" && (s.state == stateWorking || len(s.asking) > 0 || s.background > 0)
}

func (s *session) fail(reason string) {
	s.mutex.Lock()
	if s.isHalting() {
		s.enter(stateIdle)
		s.mutex.Unlock()
		return
	}
	if s.ending == "" {
		s.ending, s.reason = stateFailed, shorten.Counted(reason, reasonLimit)
		s.interrupted = s.interrupted || s.lostWhilePaused()
	}
	s.mutex.Unlock()
	go s.end(stateFailed, reason)
}

func (s *session) shutDown(reason string) {
	s.mutex.Lock()
	idle := s.state == stateIdle
	if !idle && s.ending == "" {
		s.interrupted = reason == shutdownReason
	}
	s.mutex.Unlock()
	if idle {
		s.end(stateIdle, reason)
		return
	}
	s.end(stateFailed, reason)
}

func (s *session) decide(ctx context.Context, asked asking) nodelink.AgentDecision {
	tool := visible(asked.tool)
	if len(tool) > nameLimit {
		return nodelink.AgentDecision{Reason: "the name of the tool is too long to show"}
	}
	turn, isStopping := s.currentTurn()
	if isStopping {
		return nodelink.AgentDecision{Reason: stoppedTurn, Expired: true}
	}
	dangers := s.dangersOf(asked)
	if because := s.adviceInstead(asked, dangers); because != "" {
		return nodelink.AgentDecision{Reason: because}
	}
	if len(dangers) == 0 && (s.mayRepeat(asked) || s.maySkip(asked)) {
		return nodelink.AgentDecision{Allowed: true}
	}
	select {
	case s.asking <- struct{}{}:
		defer func() { <-s.asking }()
	default:
		return nodelink.AgentDecision{Reason: "too many requests already wait for an answer"}
	}
	ctx, cancel := within(ctx, s.timing.answer)
	defer cancel()
	defer context.AfterFunc(turn, cancel)()
	approvalID := asked.id
	if approvalID == "" {
		made, err := newApprovalID()
		if err != nil {
			return nodelink.AgentDecision{Reason: "the request could not be sent"}
		}
		approvalID = made
	}
	request := nodelink.AgentApproval{
		ID: approvalID, SessionID: s.id, Run: s.run, Tool: tool, Summary: asked.summary, AnswerSeconds: s.answerSeconds, Repeatable: asked.repeat != "",
		Kind: asked.kind, Questions: asked.questions, Helper: asked.helper, Command: s.copy.tells(asked.command),
	}
	if len(dangers) > 0 {
		request.Repeatable, request.Command, request.Dangers = false, nil, dangerNames(dangers)
		defer s.opensStep(approvalID, asked)()
	}
	decision, err := s.hub.ask(ctx, s.box, request)
	if err == nil && decision.Allowed && len(dangers) > 0 {
		if step, _ := s.step(approvalID); !step.isSigned {
			s.logger.Warn("a dangerous step was allowed without a signature, so it does not run", "session", s.id)
			return nodelink.AgentDecision{Reason: unsignedStep}
		}
		return nodelink.AgentDecision{Allowed: true}
	}
	if err == nil {
		if decision.Expired {
			s.halt(tool)
		}
		s.allowRepeats(asked, decision)
		return s.withFiles(ctx, decision)
	}
	s.logger.Warn("a request of an agent was denied without an answer", "session", s.id, "error", err)
	s.add(nodelink.AgentEvent{Kind: "state", ApprovalID: approvalID}, true)
	isSilence := errors.Is(ctx.Err(), context.DeadlineExceeded)
	if isSilence {
		s.halt(tool)
	}
	if turn.Err() != nil && (s.context.Err() == nil || s.isStopped()) {
		return nodelink.AgentDecision{Reason: stoppedTurn, Expired: true}
	}
	return nodelink.AgentDecision{Reason: "no answer reached this computer", Expired: isSilence || asked.kind == nodelink.AgentAsksPlan}
}
