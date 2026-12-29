package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	startAction   = "agent.start"
	messageAction = "agent.message"
	stopAction    = "agent.stop"

	titleLimit = 200
)

var (
	errCannotContinue = errors.New("this session cannot continue, start a new one")
	errRepeated       = errors.New("this request was made before")
	errChanged        = errors.New("the session changed in the meantime, try again")
)

type request struct {
	text        string
	messageID   string
	because     string
	attachments []uuid.UUID
	carried     []nodelink.AgentAttachment
	afterTurn   bool
	isKept      bool
	goesOn      bool
	planning    bool
	worktree    *nodelink.AgentWorktreeWish
	runID       *uuid.UUID
	fork        *nodelink.AgentFork
	settles     *settledTodo
	question    bool
}

func (s *Service) start(ctx context.Context, order order) ([]store.AgentSession, error) {
	policies := s.policiesFor(ctx, order)
	if order.planFirst && slices.Contains(policies, readOnlyPolicy) {
		return nil, errNothingToPlan
	}
	ctx = context.WithoutCancel(ctx)
	if s.isAnyQuestionAway(order) {
		return s.questionAway(ctx, order)
	}
	sessions, err := s.create(ctx, order, policies)
	if errors.Is(err, errRepeated) {
		return s.repeated(ctx, order)
	}
	if err != nil {
		return nil, err
	}
	group := errgroup.Group{}
	for index, session := range sessions {
		group.Go(func() error {
			started, err := s.open(ctx, session, order.fork.wish)
			sessions[index] = started
			return err
		})
	}
	return sessions, group.Wait()
}

func (s *Service) create(ctx context.Context, order order, policies []string) ([]store.AgentSession, error) {
	ctx, cancel := context.WithTimeout(ctx, finishTimeout)
	defer cancel()
	var groupID *uuid.UUID
	if len(order.targets) > 1 {
		id, err := uuid.NewV7()
		if err != nil {
			return nil, fmt.Errorf("create a group id: %w", err)
		}
		groupID = &id
	}
	var requestKey *string
	if order.key != "" {
		requestKey = &order.key
	}
	plan := ""
	if order.planFirst {
		plan = planWanted
	}
	sites := s.sitesFor(ctx, order.targets)
	sessions := make([]store.AgentSession, 0, len(order.targets))
	err := s.arrange(ctx, func(ctx context.Context, made *arrangement) error {
		queries := made.queries
		for position, target := range order.targets {
			id, err := uuid.NewV7()
			if err != nil {
				return fmt.Errorf("create a session id: %w", err)
			}
			session, err := queries.CreateAgentSession(ctx, store.CreateAgentSessionParams{
				ID:             id,
				GroupID:        groupID,
				NodeID:         storable(target.NodeID),
				Provider:       storable(target.Provider),
				Directory:      storable(target.Directory),
				Title:          order.titleAt(target),
				Prompt:         order.prompt,
				Model:          storable(target.Model),
				Effort:         target.Effort,
				ApprovalPolicy: policies[position],
				CreatedBy:      order.caller.DeviceID,
				Now:            s.now(),
				RequestKey:     requestKey,
				Position:       int32(position),
				Attachments:    order.attachments,
				Plan:           plan,
				WorktreeFrom:   storable(target.WorktreeFrom),
				BegunBy:        order.begunBy,

				ProjectID:        order.fork.project,
				ProjectChosen:    order.fork.project != nil,
				ForkedFrom:       order.fork.source,
				ForkedAt:         order.fork.sequence,
				ConversationFrom: order.fork.conversation,
				IsQuestion:       target.Question,
				AskedLogin:       order.caller.Login,
				AskedTags:        append([]string{}, order.caller.Tags...),
				OpinionOf:        order.judges,
				OpinionAt:        order.about.sequence,
				OpinionOn:        order.about.approval,
				OpinionChanges:   order.about.changes,
				TitleBy:          writerOfTitle(order.title, order.titleBy),
			})
			if errors.Is(err, pgx.ErrNoRows) {
				return errRepeated
			}
			if err != nil {
				return fmt.Errorf("store an agent session: %w", err)
			}
			if err := s.attach(ctx, queries, id, order.attachments); err != nil {
				return err
			}
			if err := s.noteScheduled(ctx, queries, order.runID, id, resultWorking); err != nil {
				return err
			}
			if session, err = made.begin(ctx, session, siteOf(sites, session), order); err != nil {
				return err
			}
			sessions = append(sessions, session)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, session := range sessions {
		s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: session.ID.String()})
	}
	return sessions, nil
}

func (s *Service) open(ctx context.Context, session store.AgentSession, fork *nodelink.AgentFork) (store.AgentSession, error) {
	release, err := s.locks.acquire(ctx, session.ID)
	if err != nil {
		return session, err
	}
	defer release()
	current, err := s.find(ctx, session.ID)
	if err != nil {
		return session, err
	}
	launched := current
	asked, problem := s.carry(ctx, request{text: current.Prompt, attachments: current.Attachments, fork: fork})
	if problem == nil {
		launched, problem = s.launch(ctx, current, asked)
	}
	outcome := core.Succeeded
	if problem != nil {
		outcome = core.Failed
		launched, err = s.failStart(ctx, current, problem)
	}
	s.record(ctx, startAction, session.ID.String(), outcome)
	return launched, err
}

func (s *Service) failStart(ctx context.Context, session store.AgentSession, problem error) (store.AgentSession, error) {
	failed, err := s.change(ctx, session.ID, func(ctx context.Context, made *change) error {
		if made.session.Run != session.Run || !isActive(made.session.State) {
			return nil
		}
		return made.end(ctx, stateFailed, explain(problem))
	})
	if err != nil {
		return session, fmt.Errorf("record a failed start: %w", err)
	}
	return failed, nil
}

func (s *Service) launch(ctx context.Context, session store.AgentSession, asked request) (store.AgentSession, error) {
	asked.planning, asked.worktree, asked.question = session.Plan == planWanted, worktreeFor(session, asked.fork), session.IsQuestion
	skillsOff, err := s.skillsOff(ctx, session.NodeID)
	if err != nil {
		return session, err
	}
	serversOff, err := s.mcpServersOff(ctx, session.NodeID, session.Provider)
	if err != nil {
		return session, err
	}
	if asked.fork != nil {
		if session, err = s.leaveLoops(ctx, session); err != nil {
			return session, err
		}
	}
	given := s.roleAtStart(ctx, session)
	hasForgotten, err := s.goesOnFromEarlier(ctx, session)
	if err != nil {
		return session, err
	}
	timeout := startTimeout
	if asked.worktree != nil {
		timeout += makingTimeout
	}
	start := nodelink.AgentStart{
		SessionID:      session.ID.String(),
		Run:            session.Run,
		Provider:       session.Provider,
		Directory:      shownDirectory(session),
		Prompt:         asked.text,
		Model:          session.Model,
		Effort:         session.Effort,
		ApprovalPolicy: session.ApprovalPolicy,
		ResumeToken:    session.ResumeToken,
		LastEvent:      session.NodeEvent,
		AnswerSeconds:  int64(s.answerWindow(ctx) / time.Second),
		MessageID:      asked.messageID,
		GoOn:           s.agentsGoOn(ctx) && session.OpinionOf == nil,
		Attachments:    asked.carried,
		Asks:           session.OpinionOf == nil,
		Plans:          asked.planning,
		DeviceID:       session.NodeID,
		Worktree:       asked.worktree,
		Fork:           asked.fork,
		Question:       asked.question,
		SkillsOff:      skillsOff,
		MCPServersOff:  serversOff,
		Crew:           given.role,
		Phones:         given.phones,
		Devices:        given.devices,
		Notifications:  given.notifications,
		Pages:          true,
		Pictures:       true,
		Leaves:         true,
		Suggests:       given.suggests,
		Rewound:        hasForgotten,
		StoppedLoops:   loopsWhere(session, stoppedLoop.isExpected),
	}
	started, isOlder, err := s.startOn(ctx, timeout, session, asked, start)
	if nodelink.HasCode(err, nodelink.CodeForgotten) {
		asked.because = forgottenNote(session.Provider)
		if start, err = s.startAnew(ctx, session, start); err == nil {
			started, isOlder, err = s.startOn(ctx, timeout, session, asked, start)
		}
	}
	if err != nil {
		if mayHaveStarted(err) && !isUnlaunched(session) && !s.isInDoubt(session, asked, err) {
			s.stopRun(ctx, session)
		}
		return session, err
	}
	current, err := s.change(ctx, session.ID, func(_ context.Context, made *change) error {
		if made.session.Run == session.Run {
			made.session.NodeInstance = started.Instance
			made.worksIn(started.Worktree)
			made.answersIn(started.Directory)
			if asked.because != "" {
				made.add(store.CreateAgentEventsParams{Kind: kindState, Body: stateStarting, Detail: asked.because, At: made.now})
			}
			if isOlder {
				made.actsAs(askPolicy, computerHasNoAuto, made.now)
			}
		}
		return nil
	})
	if err != nil {
		s.stopRun(ctx, session)
		return session, err
	}
	if !isActive(current.State) || current.Run != session.Run {
		s.stopRun(ctx, session)
	}
	return current, nil
}

func worktreeFor(session store.AgentSession, fork *nodelink.AgentFork) *nodelink.AgentWorktreeWish {
	if session.WorktreeFrom == "" {
		return nil
	}
	wish := nodelink.AgentWorktreeWish{Name: session.Title, From: session.WorktreeFrom}
	if fork != nil {
		wish.Of = fork.SessionID
	}
	return &wish
}

func (s *Service) call(ctx context.Context, timeout time.Duration, nodeID, method string, parameters, result any) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return s.nodes.Call(ctx, nodeID, method, parameters, result)
}

func (s *Service) stopRun(ctx context.Context, session store.AgentSession) bool {
	err := s.call(context.WithoutCancel(ctx), stopTimeout, session.NodeID, nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: session.ID.String(), Run: session.Run}, nil)
	if err != nil {
		s.logger.Warn("a node did not confirm that an agent stopped", "session", session.ID, "node", session.NodeID, "error", err)
	}
	return err == nil
}

func mayHaveStarted(err error) bool {
	var refused *nodelink.Error
	return !errors.As(err, &refused) || refused.Code == nodelink.CodeInternal || refused.Code == nodelink.CodeUnavailable
}

func explain(err error) string {
	var refused *nodelink.Error
	switch {
	case errors.Is(err, errCannotContinue), errors.Is(err, errOlderNode), errors.Is(err, errAttachmentGone), errors.Is(err, errCannotPlan),
		errors.Is(err, errNoWorktrees), errors.Is(err, errWorktreeRemoved), errors.Is(err, errNoQueue), errors.Is(err, errNoForks), errors.Is(err, errNoQuestions), errors.Is(err, errNothingToJudge):
		return err.Error()
	case errors.As(err, &refused) && refused.Code == nodelink.CodeUnknownMethod:
		return "this computer does not run coding agents"
	case errors.As(err, &refused) && refused.Code != nodelink.CodeInternal:
		return shorten.Line(refused.Message, detailLimit)
	case errors.Is(err, nodelink.ErrDisconnected):
		return "the computer is not connected"
	case errors.Is(err, context.DeadlineExceeded):
		return "the computer did not answer in time"
	default:
		return "something went wrong on the computer"
	}
}

func (s *Service) send(ctx context.Context, caller identity.Caller, sessionID uuid.UUID, asked request) error {
	release, err := s.locks.acquire(ctx, sessionID)
	if err != nil {
		return err
	}
	defer release()
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return err
	}
	if err := s.attachTo(ctx, sessionID, asked.attachments); err != nil {
		return err
	}
	ctx = context.WithoutCancel(ctx)
	if err := s.pass(ctx, session, asked); err != nil {
		return clientError(err)
	}
	return s.noteAsker(ctx, session.ID, caller)
}

func (s *Service) pass(ctx context.Context, session store.AgentSession, asked request) error {
	asked, err := s.carry(ctx, asked)
	if err != nil {
		return err
	}
	if isActive(session.State) {
		err := s.callCarrying(ctx, sendTimeout, session.NodeID, nodelink.MethodAgentSend, asked, asked.sendTo(session), nil)
		if !nodelink.HasCode(err, nodelink.CodeNotFound) {
			return err
		}
		if s.isStillTelling(ctx, session, asked) {
			return errStillTelling
		}
	}
	return s.resume(ctx, session, asked)
}

func (r request) sendTo(session store.AgentSession) nodelink.AgentSend {
	return nodelink.AgentSend{
		SessionID:   session.ID.String(),
		Run:         session.Run,
		Text:        r.text,
		MessageID:   r.messageID,
		Attachments: r.carried,
	}
}

func (s *Service) find(ctx context.Context, sessionID uuid.UUID) (store.AgentSession, error) {
	session, err := s.queries.GetAgentSession(ctx, sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.AgentSession{}, errUnknownSession
	}
	if err != nil {
		return store.AgentSession{}, fmt.Errorf("read an agent session: %w", err)
	}
	return session, nil
}

func (s *Service) resume(ctx context.Context, before store.AgentSession, asked request) error {
	if before.ResumeToken == "" {
		return errCannotContinue
	}
	if before.WorktreeRemoved {
		return errWorktreeRemoved
	}
	restarted, err := s.change(ctx, before.ID, func(ctx context.Context, made *change) error {
		if made.session.Run != before.Run || isActive(made.session.State) != isActive(before.State) {
			return errChanged
		}
		if err := made.closeApprovals(ctx, "the agent started again"); err != nil {
			return err
		}
		if err := made.loseHelpers(ctx, restartedHelpers); err != nil {
			return err
		}
		made.session.Run++
		made.session.SettingsEvent, made.session.ChecksEvent = made.session.NodeEvent, made.session.NodeEvent
		made.loseWithoutChecks()
		made.session.AgentIdle = false
		made.session.State = stateStarting
		made.session.NodeInstance = ""
		if err := made.beginTurn(); err != nil {
			return err
		}
		made.session.Failure, made.session.Unanswered, made.session.Background = "", "", 0
		made.session.EndedAt = nil
		made.goOnNever()
		return made.carryStopped()
	})
	if err != nil {
		return err
	}
	if _, err := s.launch(ctx, restarted, asked); err != nil {
		if undoErr := s.undoResume(ctx, before, restarted, asked, err); undoErr != nil {
			s.logger.Error("restore an agent session", "session", before.ID, "error", undoErr)
		}
		return err
	}
	return nil
}

func (s *Service) restore(ctx context.Context, before store.AgentSession, run int64) error {
	_, err := s.change(ctx, before.ID, func(ctx context.Context, made *change) error {
		if made.session.Run != run || made.session.State != stateStarting {
			return nil
		}
		made.session.Run++
		made.session.Tasks = before.Tasks
		if isActive(before.State) && before.State != stateIdle {
			return made.end(ctx, stateFailed, lostWithResume)
		}
		made.session.AgentIdle = before.AgentIdle
		made.session.State = before.State
		made.session.Failure = before.Failure
		made.session.Unanswered = before.Unanswered
		made.session.EndedAt = before.EndedAt
		made.session.Continues, made.session.ContinueAt, made.session.ContinueTold = before.Continues, before.ContinueAt, before.ContinueTold
		return nil
	})
	return err
}

type halt struct {
	detail    string
	deviceID  string
	byManager bool
	rests     bool
}

func (s *Service) stop(ctx context.Context, caller identity.Caller, sessionID uuid.UUID) error {
	return s.endSession(ctx, sessionID, halt{detail: fmt.Sprintf("stopped from %s", core.CallerName(ctx, s.devices, caller)), deviceID: caller.DeviceID})
}

func (s *Service) endSession(ctx context.Context, sessionID uuid.UUID, wanted halt) error {
	ctx = context.WithoutCancel(ctx)
	session, ended, err := s.markEnded(ctx, sessionID, wanted)
	if err != nil {
		return err
	}
	if ended && !s.stopRun(ctx, session) {
		return s.warnUnconfirmed(ctx, sessionID)
	}
	return nil
}

func (s *Service) markEnded(ctx context.Context, sessionID uuid.UUID, wanted halt) (session store.AgentSession, ended bool, err error) {
	session, err = s.change(ctx, sessionID, func(ctx context.Context, made *change) error {
		if !goesOnByItself(made.session) {
			return nil
		}
		ended = isActive(made.session.State)
		if err := made.queries.DropWaitingAgentMessages(ctx, sessionID); err != nil {
			return fmt.Errorf("drop waiting agent messages: %w", err)
		}
		err := made.end(ctx, stateStopped, wanted.detail)
		made.outcome.deviceID, made.byManager = wanted.deviceID, wanted.byManager
		if wanted.rests {
			made.outcome = outcome{}
		}
		return err
	})
	if err != nil {
		return session, false, err
	}
	s.announceTodos(sessionID)
	return session, ended, nil
}

func (s *Service) warnUnconfirmed(ctx context.Context, sessionID uuid.UUID) error {
	_, err := s.change(ctx, sessionID, func(_ context.Context, made *change) error {
		made.add(store.CreateAgentEventsParams{
			Kind: kindError,
			Body: "the computer did not confirm the stop, so the agent may still run there. It is stopped when the computer connects again",
			At:   made.now,
		})
		return nil
	})
	return err
}
