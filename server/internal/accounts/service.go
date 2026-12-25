package accounts

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/accounts/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	checkTimeout = 20 * time.Second
	storeTimeout = 10 * time.Second
	placeMemory  = 90 * 24 * time.Hour
)

type Service struct {
	database *pgxpool.Pool
	queries  *store.Queries
	events   events.Publisher
	nodes    core.Nodes
	logger   *slog.Logger
	now      func() time.Time
	storing  sync.Mutex
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		database: dependencies.Database,
		queries:  store.New(dependencies.Database),
		events:   dependencies.Events,
		nodes:    dependencies.Nodes,
		logger:   dependencies.Logger,
		now:      dependencies.Now,
	}
}

func (s *Service) Run(context.Context) error {
	return nil
}

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodAgentAccountsTold: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			var told nodelink.AgentAccounts
			if json.Unmarshal(body, &told) != nil {
				return nil, nodelink.Errorf(nodelink.CodeInvalid, "the accounts are not valid")
			}
			if err := s.take(ctx, nodeID, told); err != nil {
				s.logger.Error("store the accounts of a node", "node", nodeID, "error", err)
				return nil, nodelink.Errorf(nodelink.CodeInternal, "the accounts were not stored")
			}
			return nil, nil
		},
	}
}

func (s *Service) list(ctx context.Context, _ *core.Empty) (*core.Output[AgentAccountList], error) {
	return s.answer(ctx, nil)
}

func (s *Service) check(ctx context.Context, _ *core.Empty) (*core.Output[AgentAccountList], error) {
	_, problems, err := s.askAll(ctx)
	if err != nil {
		return nil, err
	}
	return s.answer(ctx, problems)
}

func (s *Service) askAll(ctx context.Context) (answered []string, problems []AgentAccountProblem, failure error) {
	var mutex sync.Mutex
	var group sync.WaitGroup
	for _, nodeID := range s.nodes.WithCapability(nodelink.CapabilityAgent) {
		group.Go(func() {
			told, err := s.ask(ctx, nodeID)
			if err == nil {
				err = s.take(ctx, nodeID, told)
				mutex.Lock()
				defer mutex.Unlock()
				answered = append(answered, nodeID)
				failure = errors.Join(failure, err)
				return
			}
			mutex.Lock()
			defer mutex.Unlock()
			problems = append(problems, problemOf(nodeID, err))
		})
	}
	group.Wait()
	slices.SortFunc(problems, func(a, b AgentAccountProblem) int { return strings.Compare(a.NodeID, b.NodeID) })
	return answered, problems, failure
}

func (s *Service) ask(ctx context.Context, nodeID string) (told nodelink.AgentAccounts, err error) {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	err = s.nodes.Call(ctx, nodeID, nodelink.MethodAgentAccounts, struct{}{}, &told)
	return told, err
}

func problemOf(nodeID string, err error) AgentAccountProblem {
	problem := AgentAccountProblem{NodeID: nodeID}
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		problem.Message, problem.Outdated = "tsynapse on this computer is too old to tell limits", true
	case errors.Is(err, nodelink.ErrDisconnected):
		problem.Message = "the computer is not connected"
	case errors.Is(err, context.DeadlineExceeded):
		problem.Message = "the computer did not answer in time"
	default:
		problem.Message = "something went wrong on the computer"
	}
	return problem
}
