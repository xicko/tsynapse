package agents

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	defaultAnswerWindow = 8 * time.Hour
	olderAnswerWindow   = 10 * time.Minute
	sweepInterval       = 5 * time.Second
	startTimeout        = 20 * time.Second
	sendTimeout         = 15 * time.Second
	stopTimeout         = 20 * time.Second
	listTimeout         = 10 * time.Second
)

var finishTimeout = 10 * time.Second

const (
	stateStarting = "starting"
	stateWorking  = "working"
	stateWaiting  = "waiting"
	stateIdle     = "idle"
	stateStopped  = "stopped"
	stateFailed   = "failed"

	statusPending = "pending"
	statusAllowed = "allowed"
	statusDenied  = "denied"
	statusExpired = "expired"

	kindPrompt  = "prompt"
	kindMessage = "message"
	kindTool    = "tool"
	kindState   = "state"
	kindError   = "error"
)

type Service struct {
	database      *pgxpool.Pool
	queries       *store.Queries
	events        events.Publisher
	nodes         core.Nodes
	devices       core.Devices
	push          core.Push
	settings      core.Settings
	audit         core.Audit
	security      core.Security
	logger        *slog.Logger
	now           func() time.Time
	locks         *locks
	waiters       *waiters
	pushes        *allowances
	longestAnswer time.Duration
	presences     presences
	workers       presences
	limitPushes   limitPushes
	finishes      *finishes
	absences      *absences
	deliveries    chan struct{}
	promptsMoved  chan struct{}
	projectsMoved chan struct{}
	workMoved     chan struct{}
	mergesMoved   chan struct{}
	repairsMoved  chan struct{}
	careful       sync.Map
	queues        sync.Map
	known         sync.Map
	compared      sync.Map
	withheld      sync.Map
	simulators    sync.Map
	live          *liveViews
	crew          *crewBoard
	clones        *cloneBoard
	contents      core.Contents
	files         core.Files
	mayUse        func(caller identity.Caller) bool
	tell          core.TellMoment
	pauses        core.Pauses
	loads         core.AgentLoads
	phones        core.TestPhones
	givers        core.Givers
	approvers     core.Approvers
	consents      core.Consents
	trust         core.Trust
	deviceTools   core.DeviceTools
	weeks         core.AgentWeeks
	rooms         core.AgentRooms
	origins       []string
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		database:      dependencies.Database,
		queries:       store.New(dependencies.Database),
		events:        dependencies.Events,
		nodes:         dependencies.Nodes,
		devices:       dependencies.Devices,
		push:          dependencies.Push,
		settings:      dependencies.Settings,
		audit:         dependencies.Audit,
		security:      dependencies.Security,
		contents:      dependencies.Contents,
		files:         dependencies.Files,
		consents:      dependencies.Consents,
		logger:        dependencies.Logger,
		now:           dependencies.Now,
		locks:         newLocks(),
		waiters:       newWaiters(),
		pushes:        newAllowances(),
		finishes:      newFinishes(),
		longestAnswer: nodelink.LongestAnswer,
		absences:      newAbsences(),
		deliveries:    make(chan struct{}, 1),
		promptsMoved:  make(chan struct{}, 1),
		projectsMoved: make(chan struct{}, 1),
		workMoved:     make(chan struct{}, 1),
		mergesMoved:   make(chan struct{}, 1),
		repairsMoved:  make(chan struct{}, 1),
		live:          newLiveViews(),
		crew:          newCrewBoard(),
		clones:        newCloneBoard(),
		mayUse:        dependencies.StillAllows,
		tell:          func(core.Moment) {},
		origins:       dependencies.Config.Origins(),
	}
}

func (s *Service) Run(ctx context.Context) error {
	var group sync.WaitGroup
	defer group.Wait()
	defer s.live.stop()
	group.Go(func() { s.deliver(ctx) })
	group.Go(func() { s.forgetOld(ctx) })
	group.Go(func() { s.watchMornings(ctx) })
	group.Go(func() { s.showWork(ctx) })
	group.Go(func() { s.keepPlaced(ctx) })
	group.Go(func() { s.keepCloning(ctx) })
	group.Go(func() { s.keepTokensCounted(ctx) })
	group.Go(func() { s.keepAllowances(ctx) })
	group.Go(func() { s.keepCleared(ctx) })
	group.Go(func() { s.keepCaring(ctx, "merge pull requests that are ready", s.mergesMoved, s.mergeWhatIsReady) })
	group.Go(func() { s.keepCaring(ctx, "repair pull requests", s.repairsMoved, s.repairWhatNeedsIt) })
	ticker, silences := time.NewTicker(sweepInterval), time.NewTicker(silenceInterval)
	defer ticker.Stop()
	defer silences.Stop()
	todosSeen := s.now()
	for {
		if err := s.expireOverdue(ctx); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("expire agent approvals", "error", err)
		}
		if err := s.remindOfWaiting(ctx); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("remind of agent approvals", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		case <-silences.C:
			if err := s.tellOfSilence(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.logger.Error("tell of silent agents", "error", err)
			}
			if err := s.tellLaterFinishes(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.logger.Error("tell of agents that finished again", "error", err)
			}
			if err := s.remindOfArtifacts(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.logger.Error("remind of what agents left", "error", err)
			}
			var err error
			if todosSeen, err = s.announceDueTodos(ctx, todosSeen); err != nil && !errors.Is(err, context.Canceled) {
				s.logger.Error("tell what is due again for the owner", "error", err)
			}
			if err := s.endAbandoned(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.logger.Error("end agents of computers that no longer offer them", "error", err)
			}
		}
	}
}

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	link := &nodeHandlers{service: s, nodeID: nodeID}
	return map[string]nodelink.Handler{
		nodelink.MethodAgentEvents:    link.events,
		nodelink.MethodAgentApproval:  link.approval,
		nodelink.MethodAgentSync:      link.sync,
		nodelink.MethodAgentCrew:      link.crew,
		nodelink.MethodAgentSimulates: link.simulates,
	}
}

func (s *Service) record(ctx context.Context, action, target string, outcome core.Outcome) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	if err := s.audit.Record(ctx, action, target, outcome); err != nil {
		s.logger.Error("record an agent action", "action", action, "target", target, "error", err)
	}
}

func isActive(state string) bool {
	return state != stateStopped && state != stateFailed
}
